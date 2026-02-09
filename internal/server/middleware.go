package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// Session token management
var (
	sessionMu    sync.RWMutex
	sessionToken string
	sessionExpiry time.Time
)

// generateSessionToken creates a new random session token.
func generateSessionToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// setSession stores the current session token.
func setSession(token string, duration time.Duration) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	sessionToken = token
	sessionExpiry = time.Now().Add(duration)
}

// validateSession checks if the given token is valid.
func validateSession(token string) bool {
	sessionMu.RLock()
	defer sessionMu.RUnlock()
	return token != "" && token == sessionToken && time.Now().Before(sessionExpiry)
}

// clearSession invalidates the current session.
func clearSession() {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	sessionToken = ""
	sessionExpiry = time.Time{}
}

// extendSession extends the session expiry.
func extendSession(duration time.Duration) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	if sessionToken != "" {
		sessionExpiry = time.Now().Add(duration)
	}
}

// authMiddleware validates the session token on protected routes.
func (app *App) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Session-Token")
		if token == "" {
			// Also check query parameter (for attachment downloads)
			token = r.URL.Query().Get("token")
		}

		if !validateSession(token) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "unauthorized",
			})
			return
		}

		// Extend session on activity
		autoLock := app.Config.AutoLockMinutes
		if autoLock > 0 {
			extendSession(time.Duration(autoLock) * time.Minute)
		}

		next.ServeHTTP(w, r)
	})
}

// corsMiddleware adds CORS headers for the webview.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Session-Token")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// JSON response helpers

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeSuccess(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, data)
}
