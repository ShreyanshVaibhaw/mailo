package server

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
)

// handleAuthStatus returns whether the vault is initialized and locked.
func (app *App) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	// Check if vault data exists in app_config
	salt, _ := app.DB.GetConfig("vault_salt")

	writeSuccess(w, map[string]interface{}{
		"initialized": salt != "",
		"locked":      app.Vault.IsLocked(),
	})
}

// handleSetup creates the initial vault password (KEK/DEK model).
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
	existing, _ := app.DB.GetConfig("vault_salt")
	if existing != "" {
		writeError(w, http.StatusConflict, "vault already initialized")
		return
	}

	// Setup vault: generates DEK, derives KEK from password, encrypts DEK with KEK
	salt, encryptedDEK, err := app.Vault.Setup(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to initialize vault")
		return
	}

	// Persist salt and encrypted DEK to app_config
	if err := app.DB.SetConfig("vault_salt", base64.StdEncoding.EncodeToString(salt)); err != nil {
		app.Vault.Lock()
		writeError(w, http.StatusInternalServerError, "failed to save vault data")
		return
	}
	if err := app.DB.SetConfig("vault_dek", base64.StdEncoding.EncodeToString(encryptedDEK)); err != nil {
		app.Vault.Lock()
		writeError(w, http.StatusInternalServerError, "failed to save vault data")
		return
	}

	// Create session
	token := generateSessionToken()
	setSession(token)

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

	// Load vault data from app_config
	saltB64, err := app.DB.GetConfig("vault_salt")
	if err != nil || saltB64 == "" {
		writeError(w, http.StatusNotFound, "vault not initialized")
		return
	}
	dekB64, err := app.DB.GetConfig("vault_dek")
	if err != nil || dekB64 == "" {
		writeError(w, http.StatusNotFound, "vault not initialized")
		return
	}

	salt, err := base64.StdEncoding.DecodeString(saltB64)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "corrupt vault data")
		return
	}
	encryptedDEK, err := base64.StdEncoding.DecodeString(dekB64)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "corrupt vault data")
		return
	}

	// Try to unlock (derives KEK from password, decrypts DEK)
	if err := app.Vault.Unlock(req.Password, salt, encryptedDEK); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid password")
		return
	}

	// Load all account credentials into keyring
	accounts, err := app.DB.ListAccounts()
	if err == nil {
		for _, acct := range accounts {
			if acct.EncryptedPassword != nil {
				app.Keyring.Load(acct.ID, acct.EncryptedPassword)
			}
		}
	}

	// Create session
	token := generateSessionToken()
	setSession(token)

	writeSuccess(w, map[string]string{
		"token": token,
	})
}

// handleLock locks the vault, clears credentials, closes connections, and clears the session.
func (app *App) handleLock(w http.ResponseWriter, r *http.Request) {
	app.Pool.CloseAll()
	app.Keyring.Clear()
	app.Vault.Lock()
	clearSession()

	writeSuccess(w, map[string]string{"status": "locked"})
}
