package server

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/user/mailo/internal/store"
)

// Sync status tracking
var (
	syncMu       sync.RWMutex
	syncRunning  bool
	syncProgress string
	lastSyncTime time.Time
	lastSyncErr  string
)

func (app *App) handleSync(w http.ResponseWriter, r *http.Request) {
	syncMu.RLock()
	if syncRunning {
		syncMu.RUnlock()
		writeError(w, http.StatusConflict, "sync already in progress")
		return
	}
	syncMu.RUnlock()

	go func() {
		syncMu.Lock()
		syncRunning = true
		syncProgress = "starting"
		syncMu.Unlock()

		defer func() {
			syncMu.Lock()
			syncRunning = false
			lastSyncTime = time.Now()
			syncMu.Unlock()
		}()

		accounts, err := app.DB.ListAccounts()
		if err != nil {
			syncMu.Lock()
			lastSyncErr = err.Error()
			syncMu.Unlock()
			return
		}

		for _, acct := range accounts {
			if !acct.Enabled {
				continue
			}

			syncMu.Lock()
			syncProgress = "syncing " + acct.Name
			syncMu.Unlock()

			cred, err := app.Keyring.Retrieve(acct.ID)
			if err != nil {
				continue
			}

			if err := app.IMAP.SyncAccount(&acct, cred.Username, cred.Password, app.Config.MaxSyncDays); err != nil {
				syncMu.Lock()
				lastSyncErr = acct.Name + ": " + err.Error()
				syncMu.Unlock()
			}
		}

		syncMu.Lock()
		syncProgress = "complete"
		lastSyncErr = ""
		syncMu.Unlock()
	}()

	writeSuccess(w, map[string]string{"status": "started"})
}

func (app *App) handleSyncAccount(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "accountId")

	syncMu.RLock()
	if syncRunning {
		syncMu.RUnlock()
		writeError(w, http.StatusConflict, "sync already in progress")
		return
	}
	syncMu.RUnlock()

	acct, err := app.DB.GetAccount(accountID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	cred, err := app.Keyring.Retrieve(accountID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "credentials not found")
		return
	}

	go func() {
		syncMu.Lock()
		syncRunning = true
		syncProgress = "syncing " + acct.Name
		syncMu.Unlock()

		defer func() {
			syncMu.Lock()
			syncRunning = false
			lastSyncTime = time.Now()
			syncMu.Unlock()
		}()

		if err := app.IMAP.SyncAccount(acct, cred.Username, cred.Password, app.Config.MaxSyncDays); err != nil {
			syncMu.Lock()
			lastSyncErr = err.Error()
			syncMu.Unlock()
		} else {
			syncMu.Lock()
			lastSyncErr = ""
			syncProgress = "complete"
			syncMu.Unlock()
		}
	}()

	writeSuccess(w, map[string]string{"status": "started"})
}

func (app *App) handleSyncStatus(w http.ResponseWriter, r *http.Request) {
	syncMu.RLock()
	defer syncMu.RUnlock()

	writeSuccess(w, map[string]interface{}{
		"running":    syncRunning,
		"progress":   syncProgress,
		"last_sync":  lastSyncTime,
		"last_error": lastSyncErr,
	})
}

// Settings handlers

func (app *App) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	writeSuccess(w, app.Config.Get())
}

func (app *App) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	app.Config.Update(updates)
	if err := app.Config.Save(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save settings")
		return
	}

	writeSuccess(w, app.Config.Get())
}

func (app *App) handleListFolders(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "accountId")

	folders, err := app.DB.ListFolders(accountID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if folders == nil {
		folders = []store.Folder{}
	}
	writeSuccess(w, folders)
}
