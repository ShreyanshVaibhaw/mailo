package server

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"mailo/internal/crypto"
	"mailo/internal/mail"
	"mailo/internal/store"
)

// App holds all dependencies for the HTTP server.
type App struct {
	DB       *store.DB
	Vault    *crypto.Vault
	Keyring  *crypto.Keyring
	Pool     *mail.Pool
	UIAssets embed.FS
	DataDir  string
}

// NewRouter creates the HTTP router with all API routes.
func NewRouter(app *App) http.Handler {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.Compress(5))
	r.Use(corsMiddleware)

	// Public routes (no auth required)
	r.Post("/api/auth/setup", app.handleSetup)
	r.Post("/api/auth/unlock", app.handleUnlock)
	r.Get("/api/auth/status", app.handleAuthStatus)

	// Protected routes (require session token)
	r.Group(func(r chi.Router) {
		r.Use(app.authMiddleware)

		// Auth
		r.Post("/api/auth/lock", app.handleLock)

		// Accounts
		r.Get("/api/accounts/detect", app.handleDetectProvider)
		r.Post("/api/accounts", app.handleCreateAccount)
		r.Get("/api/accounts", app.handleListAccounts)
		r.Get("/api/accounts/{id}", app.handleGetAccount)
		r.Put("/api/accounts/{id}", app.handleUpdateAccount)
		r.Delete("/api/accounts/{id}", app.handleDeleteAccount)

		// Sync
		r.Post("/api/sync", app.handleSyncAll)
		r.Post("/api/sync/{id}", app.handleSyncAccount)

		// Mail
		r.Get("/api/mail", app.handleListMessages)
		r.Get("/api/mail/{id}", app.handleGetMessage)
		r.Put("/api/mail/{id}/read", app.handleMarkRead)
		r.Put("/api/mail/{id}/star", app.handleMarkStar)
		r.Delete("/api/mail/{id}", app.handleDeleteMessage)
		r.Post("/api/mail/send", app.handleSendMessage)
		r.Post("/api/mail/bulk-delete", app.handleBulkDelete)

		// Attachments
		r.Get("/api/mail/{id}/attachments", app.handleListAttachments)
		r.Get("/api/attachments/{id}", app.handleGetAttachment)

		// Labels
		r.Get("/api/labels", app.handleListLabels)
		r.Post("/api/labels", app.handleCreateLabel)
		r.Delete("/api/labels/{id}", app.handleDeleteLabel)

		// Config
		r.Get("/api/config/theme", app.handleGetTheme)
		r.Put("/api/config/theme", app.handleSetTheme)
	})

	// Serve embedded UI assets
	subFS, err := fs.Sub(app.UIAssets, "ui")
	if err == nil {
		fileServer := http.FileServer(http.FS(subFS))
		r.Handle("/*", fileServer)
	}

	return r
}
