package server

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/user/mailo/internal/config"
	"github.com/user/mailo/internal/crypto"
	"github.com/user/mailo/internal/mail"
	"github.com/user/mailo/internal/store"
)

// App holds all dependencies for the HTTP server.
type App struct {
	DB      *store.DB
	Vault   *crypto.Vault
	Keyring *crypto.Keyring
	Config  *config.Config
	IMAP    *mail.IMAPClient
	SMTP    *mail.SMTPClient
	Pool    *mail.Pool
	UIAssets embed.FS
}

// NewRouter creates the HTTP router with all routes.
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

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(app.authMiddleware)

		// Auth
		r.Post("/api/auth/lock", app.handleLock)
		r.Post("/api/auth/change-password", app.handleChangePassword)

		// Accounts
		r.Get("/api/accounts", app.handleListAccounts)
		r.Post("/api/accounts", app.handleCreateAccount)
		r.Get("/api/accounts/{id}", app.handleGetAccount)
		r.Put("/api/accounts/{id}", app.handleUpdateAccount)
		r.Delete("/api/accounts/{id}", app.handleDeleteAccount)
		r.Post("/api/accounts/{id}/test", app.handleTestAccount)

		// Folders
		r.Get("/api/accounts/{accountId}/folders", app.handleListFolders)

		// Mail
		r.Get("/api/messages", app.handleListMessages)
		r.Get("/api/messages/{id}", app.handleGetMessage)
		r.Put("/api/messages/{id}/read", app.handleMarkRead)
		r.Put("/api/messages/{id}/star", app.handleMarkStarred)
		r.Put("/api/messages/{id}/move", app.handleMoveMessage)
		r.Delete("/api/messages/{id}", app.handleDeleteMessage)
		r.Get("/api/messages/{id}/thread", app.handleGetThread)

		// Compose / Send
		r.Post("/api/send", app.handleSendMessage)

		// Attachments
		r.Get("/api/messages/{messageId}/attachments", app.handleListAttachments)
		r.Get("/api/attachments/{id}", app.handleGetAttachment)

		// Labels
		r.Get("/api/labels", app.handleListLabels)
		r.Post("/api/labels", app.handleCreateLabel)
		r.Put("/api/labels/{id}", app.handleUpdateLabel)
		r.Delete("/api/labels/{id}", app.handleDeleteLabel)
		r.Post("/api/messages/{messageId}/labels/{labelId}", app.handleAddLabel)
		r.Delete("/api/messages/{messageId}/labels/{labelId}", app.handleRemoveLabel)

		// Contact Groups
		r.Get("/api/groups", app.handleListGroups)
		r.Post("/api/groups", app.handleCreateGroup)
		r.Put("/api/groups/{id}", app.handleUpdateGroup)
		r.Delete("/api/groups/{id}", app.handleDeleteGroup)
		r.Post("/api/groups/{id}/members", app.handleAddGroupMember)
		r.Delete("/api/groups/{id}/members/{email}", app.handleRemoveGroupMember)

		// Sync
		r.Post("/api/sync", app.handleSync)
		r.Post("/api/sync/{accountId}", app.handleSyncAccount)
		r.Get("/api/sync/status", app.handleSyncStatus)

		// Settings
		r.Get("/api/settings", app.handleGetSettings)
		r.Put("/api/settings", app.handleUpdateSettings)
	})

	// Serve embedded UI assets
	subFS, err := fs.Sub(app.UIAssets, "ui")
	if err == nil {
		fileServer := http.FileServer(http.FS(subFS))
		r.Handle("/*", fileServer)
	}

	return r
}
