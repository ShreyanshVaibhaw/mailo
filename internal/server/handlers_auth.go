package server

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/user/mailo/internal/crypto"
)

// handleAuthStatus returns whether the vault is initialized and locked.
func (app *App) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	// Check if vault data exists
	var count int
	app.DB.Conn().QueryRow("SELECT COUNT(*) FROM vault WHERE id = 1").Scan(&count)

	writeSuccess(w, map[string]interface{}{
		"initialized": count > 0,
		"locked":      app.Vault.IsLocked(),
	})
}

// handleSetup creates the initial vault password.
func (app *App) handleSetup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	// Check if already initialized
	var count int
	app.DB.Conn().QueryRow("SELECT COUNT(*) FROM vault WHERE id = 1").Scan(&count)
	if count > 0 {
		writeError(w, http.StatusConflict, "vault already initialized")
		return
	}

	// Initialize vault
	vaultData, err := app.Vault.Initialize(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to initialize vault")
		return
	}

	// Persist vault data
	_, err = app.DB.Conn().Exec(`
		INSERT INTO vault (id, salt, key_hash, verify_salt)
		VALUES (1, ?, ?, ?)`,
		vaultData.Salt, vaultData.KeyHash, vaultData.VerifySalt)
	if err != nil {
		app.Vault.Lock()
		writeError(w, http.StatusInternalServerError, "failed to save vault data")
		return
	}

	// Create session
	token := generateSessionToken()
	duration := time.Duration(app.Config.AutoLockMinutes) * time.Minute
	if duration == 0 {
		duration = 24 * time.Hour
	}
	setSession(token, duration)

	writeSuccess(w, map[string]string{
		"token": token,
	})
}

// handleUnlock verifies the password and creates a session.
func (app *App) handleUnlock(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Load vault data from DB
	vaultData := &crypto.VaultData{}
	err := app.DB.Conn().QueryRow(
		"SELECT salt, key_hash, verify_salt FROM vault WHERE id = 1").Scan(
		&vaultData.Salt, &vaultData.KeyHash, &vaultData.VerifySalt)
	if err != nil {
		writeError(w, http.StatusNotFound, "vault not initialized")
		return
	}

	// Try to unlock
	if err := app.Vault.Unlock(req.Password, vaultData); err != nil {
		if err == crypto.ErrInvalidPassword {
			writeError(w, http.StatusUnauthorized, "invalid password")
			return
		}
		writeError(w, http.StatusInternalServerError, "unlock failed")
		return
	}

	// Load credentials into keyring
	rows, err := app.DB.Conn().Query("SELECT id, credential_data FROM accounts WHERE enabled = 1")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id string
			var credData []byte
			if rows.Scan(&id, &credData) == nil {
				app.Keyring.Load(id, credData)
			}
		}
	}

	// Create session
	token := generateSessionToken()
	duration := time.Duration(app.Config.AutoLockMinutes) * time.Minute
	if duration == 0 {
		duration = 24 * time.Hour
	}
	setSession(token, duration)

	writeSuccess(w, map[string]string{
		"token": token,
	})
}

// handleLock locks the vault and clears the session.
func (app *App) handleLock(w http.ResponseWriter, r *http.Request) {
	app.Vault.Lock()
	app.Keyring.Clear()
	clearSession()

	writeSuccess(w, map[string]string{"status": "locked"})
}

// handleChangePassword changes the vault password.
func (app *App) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.NewPassword) < 8 {
		writeError(w, http.StatusBadRequest, "new password must be at least 8 characters")
		return
	}

	// Verify current password
	vaultData := &crypto.VaultData{}
	err := app.DB.Conn().QueryRow(
		"SELECT salt, key_hash, verify_salt FROM vault WHERE id = 1").Scan(
		&vaultData.Salt, &vaultData.KeyHash, &vaultData.VerifySalt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load vault data")
		return
	}

	// The vault is already unlocked at this point, but verify the current password
	testVault := crypto.NewVault()
	if err := testVault.Unlock(req.CurrentPassword, vaultData); err != nil {
		writeError(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}
	testVault.Lock()

	// Change password
	newVaultData, err := app.Vault.ChangePassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}

	// Re-encrypt all credentials with new key
	masterKey, err := app.Vault.MasterKey()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get new master key")
		return
	}

	accounts, err := app.DB.ListAccounts()
	if err == nil {
		for _, acct := range accounts {
			cred, err := app.Keyring.Retrieve(acct.ID)
			if err != nil {
				continue
			}
			// Re-encrypt with new key
			newEncrypted, err := crypto.Encrypt([]byte(cred.Username+"\x00"+cred.Password), masterKey)
			if err != nil {
				continue
			}
			app.Keyring.Load(acct.ID, newEncrypted)
			app.DB.Conn().Exec("UPDATE accounts SET credential_data = ? WHERE id = ?", newEncrypted, acct.ID)
		}
	}

	// Update vault data in DB
	_, err = app.DB.Conn().Exec(`
		UPDATE vault SET salt = ?, key_hash = ?, verify_salt = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = 1`,
		newVaultData.Salt, newVaultData.KeyHash, newVaultData.VerifySalt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to persist new vault data")
		return
	}

	writeSuccess(w, map[string]string{"status": "password_changed"})
}
