package server

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
)

func (app *App) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	salt, _ := app.DB.GetConfig("vault_salt")

	writeSuccess(w, map[string]interface{}{
		"initialized": salt != "",
		"locked":      app.Vault.IsLocked(),
	})
}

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

	existing, _ := app.DB.GetConfig("vault_salt")
	if existing != "" {
		writeError(w, http.StatusConflict, "vault already initialized")
		return
	}

	salt, encryptedDEK, err := app.Vault.Setup(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to initialize vault")
		return
	}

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

	token := generateSessionToken()
	setSession(token)
	app.resetAutoLock()

	writeSuccess(w, map[string]string{"token": token})
}

func (app *App) handleUnlock(w http.ResponseWriter, r *http.Request) {
	if err := checkLockout(); err != nil {
		writeError(w, http.StatusTooManyRequests, err.Error())
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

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

	if err := app.Vault.Unlock(req.Password, salt, encryptedDEK); err != nil {
		recordFailedAttempt()
		writeError(w, http.StatusUnauthorized, "invalid password")
		return
	}

	resetFailedAttempts()

	accounts, err := app.DB.ListAccounts()
	if err == nil {
		for _, acct := range accounts {
			if acct.EncryptedPassword != nil {
				app.Keyring.Load(acct.ID, acct.EncryptedPassword)
			}
		}
	}

	app.LoadAutoLockTimeout()

	token := generateSessionToken()
	setSession(token)
	app.resetAutoLock()

	writeSuccess(w, map[string]string{"token": token})
}

func (app *App) handleLock(w http.ResponseWriter, r *http.Request) {
	app.stopAutoLock()
	app.Pool.CloseAll()
	app.Keyring.Clear()
	app.Vault.Lock()
	clearSession()

	writeSuccess(w, map[string]string{"status": "locked"})
}

func (app *App) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.New) < 8 {
		writeError(w, http.StatusBadRequest, "new password must be at least 8 characters")
		return
	}

	saltB64, _ := app.DB.GetConfig("vault_salt")
	dekB64, _ := app.DB.GetConfig("vault_dek")
	salt, _ := base64.StdEncoding.DecodeString(saltB64)
	encDEK, _ := base64.StdEncoding.DecodeString(dekB64)

	if !app.Vault.VerifyPassword(req.Current, salt, encDEK) {
		writeError(w, http.StatusUnauthorized, "invalid current password")
		return
	}

	newSalt, newEncDEK, err := app.Vault.ChangePassword(req.New)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to change password")
		return
	}

	if err := app.DB.SetConfig("vault_salt", base64.StdEncoding.EncodeToString(newSalt)); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save vault data")
		return
	}
	if err := app.DB.SetConfig("vault_dek", base64.StdEncoding.EncodeToString(newEncDEK)); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save vault data")
		return
	}

	writeSuccess(w, map[string]string{"status": "changed"})
}
