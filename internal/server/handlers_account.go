package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"mailo/internal/crypto"
	"mailo/internal/mail"
	"mailo/internal/store"
)

type providerConfig struct {
	IMAPHost string `json:"imap_host"`
	IMAPPort int    `json:"imap_port"`
	SMTPHost string `json:"smtp_host"`
	SMTPPort int    `json:"smtp_port"`
}

var providers = map[string]providerConfig{
	"gmail.com":      {"imap.gmail.com", 993, "smtp.gmail.com", 587},
	"googlemail.com": {"imap.gmail.com", 993, "smtp.gmail.com", 587},
	"outlook.com":    {"outlook.office365.com", 993, "smtp.office365.com", 587},
	"hotmail.com":    {"outlook.office365.com", 993, "smtp.office365.com", 587},
	"live.com":       {"outlook.office365.com", 993, "smtp.office365.com", 587},
	"yahoo.com":      {"imap.mail.yahoo.com", 993, "smtp.mail.yahoo.com", 587},
	"icloud.com":     {"imap.mail.me.com", 993, "smtp.mail.me.com", 587},
	"me.com":         {"imap.mail.me.com", 993, "smtp.mail.me.com", 587},
	"mac.com":        {"imap.mail.me.com", 993, "smtp.mail.me.com", 587},
	"zoho.com":       {"imap.zoho.com", 993, "smtp.zoho.com", 587},
	"fastmail.com":   {"imap.fastmail.com", 993, "smtp.fastmail.com", 587},
	"protonmail.com": {"127.0.0.1", 1143, "127.0.0.1", 1025},
	"pm.me":          {"127.0.0.1", 1143, "127.0.0.1", 1025},
}

func (app *App) handleDetectProvider(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	if email == "" {
		writeError(w, http.StatusBadRequest, "email is required")
		return
	}

	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 {
		writeError(w, http.StatusBadRequest, "invalid email address")
		return
	}

	domain := strings.ToLower(parts[1])
	if cfg, ok := providers[domain]; ok {
		writeSuccess(w, cfg)
		return
	}

	// Default guess based on domain
	writeSuccess(w, providerConfig{
		IMAPHost: "imap." + domain,
		IMAPPort: 993,
		SMTPHost: "smtp." + domain,
		SMTPPort: 587,
	})
}

func (app *App) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		IMAPHost string `json:"imap_host"`
		IMAPPort int    `json:"imap_port"`
		SMTPHost string `json:"smtp_host"`
		SMTPPort int    `json:"smtp_port"`
		Color    string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}
	if req.IMAPHost == "" || req.SMTPHost == "" {
		writeError(w, http.StatusBadRequest, "IMAP and SMTP hosts are required")
		return
	}
	if req.IMAPPort == 0 {
		req.IMAPPort = 993
	}
	if req.SMTPPort == 0 {
		req.SMTPPort = 587
	}
	if req.Name == "" {
		req.Name = req.Email
	}
	if req.Color == "" {
		req.Color = "#4A90D9"
	}

	// Validate IMAP connection
	if err := mail.ValidateIMAP(req.IMAPHost, req.IMAPPort, req.Email, req.Password); err != nil {
		writeError(w, http.StatusBadRequest, "IMAP validation failed: "+err.Error())
		return
	}

	// Validate SMTP connection
	if err := mail.ValidateSMTP(req.SMTPHost, req.SMTPPort, req.Email, req.Password); err != nil {
		writeError(w, http.StatusBadRequest, "SMTP validation failed: "+err.Error())
		return
	}

	// Pre-generate account ID so we can store the credential
	acctID := uuid.New().String()

	encrypted, err := app.Keyring.Store(acctID, &crypto.Credential{
		Username: req.Email,
		Password: req.Password,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to encrypt credentials")
		return
	}

	acct := &store.Account{
		ID:                acctID,
		Name:              req.Name,
		Email:             req.Email,
		IMAPHost:          req.IMAPHost,
		IMAPPort:          req.IMAPPort,
		SMTPHost:          req.SMTPHost,
		SMTPPort:          req.SMTPPort,
		EncryptedPassword: encrypted,
		Color:             req.Color,
		Enabled:           true,
	}
	if err := app.DB.CreateAccount(acct); err != nil {
		app.Keyring.Remove(acctID)
		writeError(w, http.StatusInternalServerError, "failed to create account")
		return
	}

	writeJSON(w, http.StatusCreated, acct)
}

func (app *App) handleListAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := app.DB.ListAccounts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list accounts")
		return
	}
	if accounts == nil {
		accounts = []store.Account{}
	}
	writeSuccess(w, accounts)
}

func (app *App) handleGetAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	acct, err := app.DB.GetAccount(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}
	writeSuccess(w, acct)
}

func (app *App) handleUpdateAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	acct, err := app.DB.GetAccount(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}

	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		IMAPHost string `json:"imap_host"`
		IMAPPort int    `json:"imap_port"`
		SMTPHost string `json:"smtp_host"`
		SMTPPort int    `json:"smtp_port"`
		Color    string `json:"color"`
		Enabled  *bool  `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name != "" {
		acct.Name = req.Name
	}
	if req.Email != "" {
		acct.Email = req.Email
	}
	if req.IMAPHost != "" {
		acct.IMAPHost = req.IMAPHost
	}
	if req.IMAPPort != 0 {
		acct.IMAPPort = req.IMAPPort
	}
	if req.SMTPHost != "" {
		acct.SMTPHost = req.SMTPHost
	}
	if req.SMTPPort != 0 {
		acct.SMTPPort = req.SMTPPort
	}
	if req.Color != "" {
		acct.Color = req.Color
	}
	if req.Enabled != nil {
		acct.Enabled = *req.Enabled
	}

	// If password changed, re-encrypt
	if req.Password != "" {
		encrypted, err := app.Keyring.Store(acct.ID, &crypto.Credential{
			Username: acct.Email,
			Password: req.Password,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to encrypt credentials")
			return
		}
		acct.EncryptedPassword = encrypted
	}

	if err := app.DB.UpdateAccount(acct); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update account")
		return
	}

	writeSuccess(w, acct)
}

func (app *App) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	app.Pool.Remove(id)
	app.Keyring.Remove(id)

	if err := app.DB.DeleteAccount(id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete account")
		return
	}

	writeSuccess(w, map[string]string{"status": "deleted"})
}
