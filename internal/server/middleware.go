package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const sessionTimeout = 30 * time.Minute

// Session token management
var (
	sessionMu     sync.RWMutex
	sessionToken  string
	sessionExpiry time.Time
)

func generateSessionToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func setSession(token string) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	sessionToken = token
	sessionExpiry = time.Now().Add(sessionTimeout)
}

func validateSession(token string) bool {
	sessionMu.RLock()
	defer sessionMu.RUnlock()
	return token != "" && token == sessionToken && time.Now().Before(sessionExpiry)
}

func clearSession() {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	sessionToken = ""
	sessionExpiry = time.Time{}
}

func extendSession() {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	if sessionToken != "" {
		sessionExpiry = time.Now().Add(sessionTimeout)
	}
}

// Auto-lock timer — locks vault after inactivity
var (
	autoLockMu      sync.Mutex
	autoLockTimer   *time.Timer
	autoLockTimeout = 15 * time.Minute
)

func (app *App) resetAutoLock() {
	autoLockMu.Lock()
	defer autoLockMu.Unlock()
	if autoLockTimer != nil {
		autoLockTimer.Stop()
	}
	timeout := autoLockTimeout
	autoLockTimer = time.AfterFunc(timeout, func() {
		app.Pool.CloseAll()
		app.Keyring.Clear()
		app.Vault.Lock()
		clearSession()
	})
}

func (app *App) stopAutoLock() {
	autoLockMu.Lock()
	defer autoLockMu.Unlock()
	if autoLockTimer != nil {
		autoLockTimer.Stop()
		autoLockTimer = nil
	}
}

// LoadAutoLockTimeout reads the configured timeout from app_config.
func (app *App) LoadAutoLockTimeout() {
	val, err := app.DB.GetConfig("auto_lock_minutes")
	if err == nil && val != "" {
		mins, err := strconv.Atoi(val)
		if err == nil && mins > 0 {
			autoLockMu.Lock()
			autoLockTimeout = time.Duration(mins) * time.Minute
			autoLockMu.Unlock()
		}
	}
}

// Failed password lockout
var (
	lockoutMu       sync.Mutex
	failedAttempts  int
	lockoutUntil    time.Time
)

func checkLockout() error {
	lockoutMu.Lock()
	defer lockoutMu.Unlock()
	if time.Now().Before(lockoutUntil) {
		remaining := time.Until(lockoutUntil).Seconds()
		return fmt.Errorf("too many attempts, try again in %.0f seconds", remaining)
	}
	return nil
}

func recordFailedAttempt() {
	lockoutMu.Lock()
	defer lockoutMu.Unlock()
	failedAttempts++
	if failedAttempts >= 5 {
		shift := failedAttempts - 5
		if shift > 4 {
			shift = 4
		}
		duration := time.Duration(30*(1<<shift)) * time.Second
		lockoutUntil = time.Now().Add(duration)
	}
}

func resetFailedAttempts() {
	lockoutMu.Lock()
	defer lockoutMu.Unlock()
	failedAttempts = 0
	lockoutUntil = time.Time{}
}

// authMiddleware validates the session token on protected routes.
func (app *App) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Session-Token")
		if token == "" {
			token = r.URL.Query().Get("token")
		}

		if !validateSession(token) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "unauthorized",
			})
			return
		}

		extendSession()
		app.resetAutoLock()

		next.ServeHTTP(w, r)
	})
}

// cspMiddleware adds Content-Security-Policy header.
func cspMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'")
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
