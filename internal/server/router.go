package server

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"mailo/internal/crypto"
	"mailo/internal/store"
)

// App holds all dependencies for the HTTP server.
type App struct {
	DB       *store.DB
	Vault    *crypto.Vault
	UIAssets embed.FS
}

// NewRouter creates the HTTP router with auth-only routes for Phase 1.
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

		r.Post("/api/auth/lock", app.handleLock)
	})

	// Serve embedded UI assets
	subFS, err := fs.Sub(app.UIAssets, "ui")
	if err == nil {
		fileServer := http.FileServer(http.FS(subFS))
		r.Handle("/*", fileServer)
	}

	return r
}
