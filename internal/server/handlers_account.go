package server

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/user/mailo/internal/crypto"
	"github.com/user/mailo/internal/store"
)

type accountRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	IMAPHost string `json:"imap_host"`
	IMAPPort int    `json:"imap_port"`
	SMTPHost string `json:"smtp_host"`
	SMTPPort int    `json:"smtp_port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Color    string `json:"color"`
}

func (app *App) handleListAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := app.DB.ListAccounts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Strip credential data from response
	for i := range accounts {
		accounts[i].CredentialData = ""
	}

	if accounts == nil {
		accounts = []store.Account{}
	}
	writeSuccess(w, accounts)
}

func (app *App) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	var req accountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" || req.Email == "" || req.IMAPHost == "" || req.SMTPHost == "" {
		writeError(w, http.StatusBadRequest, "name, email, imap_host, and smtp_host are required")
		return
	}

	if req.IMAPPort == 0 {
		req.IMAPPort = 993
	}
	if req.SMTPPort == 0 {
		req.SMTPPort = 587
	}
	if req.Color == "" {
		req.Color = "#4A90D9"
	}

	// Encrypt credentials
	cred := &crypto.Credential{
		Username: req.Username,
		Password: req.Password,
	}

	acct := &store.Account{
		Name:     req.Name,
		Email:    req.Email,
		IMAPHost: req.IMAPHost,
		IMAPPort: req.IMAPPort,
		SMTPHost: req.SMTPHost,
		SMTPPort: req.SMTPPort,
		Color:    req.Color,
		Enabled:  true,
	}

	encryptedData, err := app.Keyring.Store(acct.ID, cred)
	if err != nil {
		// If account ID not set yet, generate it first
		acct.ID = generateAccountID()
		encryptedData, err = app.Keyring.Store(acct.ID, cred)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to encrypt credentials")
			return
		}
	}

	acct.CredentialData = base64.StdEncoding.EncodeToString(encryptedData)

	if err := app.DB.CreateAccount(acct); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	acct.CredentialData = ""
	writeJSON(w, http.StatusCreated, acct)
}

func (app *App) handleGetAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	acct, err := app.DB.GetAccount(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	acct.CredentialData = ""
	writeSuccess(w, acct)
}

func (app *App) handleUpdateAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req accountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	acct, err := app.DB.GetAccount(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	// Update fields
	if req.Name != "" {
		acct.Name = req.Name
	}
	if req.Email != "" {
		acct.Email = req.Email
	}
	if req.IMAPHost != "" {
		acct.IMAPHost = req.IMAPHost
	}
	if req.IMAPPort > 0 {
		acct.IMAPPort = req.IMAPPort
	}
	if req.SMTPHost != "" {
		acct.SMTPHost = req.SMTPHost
	}
	if req.SMTPPort > 0 {
		acct.SMTPPort = req.SMTPPort
	}
	if req.Color != "" {
		acct.Color = req.Color
	}

	// Re-encrypt credentials if changed
	if req.Username != "" || req.Password != "" {
		oldCred, _ := app.Keyring.Retrieve(id)
		username := req.Username
		password := req.Password
		if username == "" && oldCred != nil {
			username = oldCred.Username
		}
		if password == "" && oldCred != nil {
			password = oldCred.Password
		}

		cred := &crypto.Credential{Username: username, Password: password}
		encData, err := app.Keyring.Store(id, cred)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to encrypt credentials")
			return
		}
		acct.CredentialData = base64.StdEncoding.EncodeToString(encData)
	}

	if err := app.DB.UpdateAccount(acct); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	acct.CredentialData = ""
	writeSuccess(w, acct)
}

func (app *App) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := app.DB.DeleteAccount(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	app.Keyring.Remove(id)
	app.Pool.CloseAccount(id)

	writeSuccess(w, map[string]string{"status": "deleted"})
}

func (app *App) handleTestAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	cred, err := app.Keyring.Retrieve(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "credentials not found")
		return
	}

	acct, err := app.DB.GetAccount(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	// Test IMAP connection
	client, err := app.Pool.Get(id, acct.IMAPHost, acct.IMAPPort, cred.Username, cred.Password)
	if err != nil {
		writeError(w, http.StatusBadGateway, "IMAP connection failed: "+err.Error())
		return
	}
	app.Pool.Put(id, client)

	writeSuccess(w, map[string]string{"status": "ok"})
}

func generateAccountID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
