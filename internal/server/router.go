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
	Idle     *mail.IdleManager
	WS       *WSHub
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
	r.Use(cspMiddleware)

	// WebSocket (auth via query param)
	r.Get("/ws", app.handleWS)

	// Public routes (no auth required)
	r.Post("/api/auth/setup", app.handleSetup)
	r.Post("/api/auth/unlock", app.handleUnlock)
	r.Get("/api/auth/status", app.handleAuthStatus)

	// Protected routes (require session token)
	r.Group(func(r chi.Router) {
		r.Use(app.authMiddleware)

		// Auth
		r.Post("/api/auth/lock", app.handleLock)
		r.Put("/api/auth/password", app.handleChangePassword)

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
		r.Post("/api/idle/start", app.handleStartIdle)
		r.Post("/api/idle/stop", app.handleStopIdle)

		// Mail
		r.Get("/api/mail", app.handleListMessages)
		r.Get("/api/mail/{id}", app.handleGetMessage)
		r.Put("/api/mail/{id}/read", app.handleMarkRead)
		r.Put("/api/mail/{id}/star", app.handleMarkStar)
		r.Put("/api/mail/{id}/move", app.handleMoveMessage)
		r.Put("/api/mail/{id}/undelete", app.handleUndeleteMessage)
		r.Delete("/api/mail/{id}", app.handleDeleteMessage)
		r.Post("/api/mail/send", app.handleSendMessage)
		r.Post("/api/mail/bulk-delete", app.handleBulkDelete)
		r.Post("/api/mail/bulk-read", app.handleBulkRead)
		r.Post("/api/mail/bulk-move", app.handleBulkMove)
		r.Post("/api/mail/bulk-star", app.handleBulkStar)
		r.Post("/api/mail/bulk-labels", app.handleBulkLabels)
		r.Post("/api/mail/mark-all-read", app.handleMarkAllRead)
		r.Post("/api/mail/empty-trash", app.handleEmptyTrash)
		r.Post("/api/mail/empty-spam", app.handleEmptySpam)
		r.Get("/api/mail/stats", app.handleGetStats)

		// Attachments
		r.Get("/api/mail/{id}/attachments", app.handleListAttachments)
		r.Get("/api/attachments/{id}", app.handleGetAttachment)

		// Labels
		r.Get("/api/labels", app.handleListLabels)
		r.Post("/api/labels", app.handleCreateLabel)
		r.Put("/api/labels/{id}", app.handleUpdateLabel)
		r.Delete("/api/labels/{id}", app.handleDeleteLabel)
		r.Put("/api/mail/{id}/labels", app.handleAssignLabels)
		r.Delete("/api/mail/{id}/labels/{labelId}", app.handleRemoveLabelFromMessage)

		// Config
		r.Get("/api/config/theme", app.handleGetTheme)
		r.Put("/api/config/theme", app.handleSetTheme)
		r.Get("/api/config/{key}", app.handleGetConfig)
		r.Put("/api/config/{key}", app.handleSetConfig)
	})

	// Serve embedded UI assets
	subFS, err := fs.Sub(app.UIAssets, "ui")
	if err == nil {
		fileServer := http.FileServer(http.FS(subFS))
		r.Handle("/*", fileServer)
	}

	return r
}
