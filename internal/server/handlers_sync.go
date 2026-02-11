package server

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"mailo/internal/mail"
)

func (app *App) handleSyncAll(w http.ResponseWriter, r *http.Request) {
	accounts, err := app.DB.ListAccounts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list accounts")
		return
	}

	var results []map[string]interface{}
	for _, acct := range accounts {
		if !acct.Enabled {
			continue
		}

		result, err := app.syncAccount(acct.ID)
		entry := map[string]interface{}{
			"account_id": acct.ID,
			"email":      acct.Email,
		}
		if err != nil {
			entry["error"] = err.Error()
		} else {
			entry["new_messages"] = result.NewMessages
			entry["folders"] = result.Folders
		}
		results = append(results, entry)
	}

	if results == nil {
		results = []map[string]interface{}{}
	}

	// Broadcast sync complete via WebSocket
	if app.WS != nil {
		app.WS.Broadcast(WSEvent{Type: "sync_complete", Data: results})
	}

	writeSuccess(w, map[string]interface{}{"results": results})
}

func (app *App) handleSyncAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	result, err := app.syncAccount(id)
	if err != nil {
		if app.WS != nil {
			app.WS.Broadcast(WSEvent{Type: "sync_error", Data: map[string]string{
				"account_id": id, "error": err.Error(),
			}})
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, result)
}

func (app *App) syncAccount(accountID string) (*mail.SyncResult, error) {
	acct, err := app.DB.GetAccount(accountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}

	cred, err := app.Keyring.Retrieve(accountID)
	if err != nil {
		return nil, fmt.Errorf("no credentials: %w", err)
	}

	client := app.Pool.Get(accountID)
	if client == nil {
		client, err = mail.ConnectIMAP(acct.IMAPHost, acct.IMAPPort, cred.Username, cred.Password)
		if err != nil {
			return nil, fmt.Errorf("IMAP connect: %w", err)
		}
	}

	result, err := mail.SyncAccount(client, accountID, app.DB, app.DataDir)
	if err != nil {
		client.Close()
		app.Pool.Remove(accountID)
		return nil, err
	}

	app.Pool.Put(accountID, client)
	app.DB.UpdateAccountSyncTime(accountID)

	return result, nil
}

// handleStartIdle starts IMAP IDLE watchers for all enabled accounts.
func (app *App) handleStartIdle(w http.ResponseWriter, r *http.Request) {
	if app.Idle == nil {
		writeError(w, http.StatusInternalServerError, "IDLE not available")
		return
	}

	accounts, err := app.DB.ListAccounts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list accounts")
		return
	}

	started := 0
	for _, acct := range accounts {
		if !acct.Enabled {
			continue
		}
		cred, err := app.Keyring.Retrieve(acct.ID)
		if err != nil {
			continue
		}
		app.Idle.Watch(acct.ID, &acct, cred.Username, cred.Password)
		started++
	}

	writeSuccess(w, map[string]int{"started": started})
}

// handleStopIdle stops all IMAP IDLE watchers.
func (app *App) handleStopIdle(w http.ResponseWriter, r *http.Request) {
	if app.Idle != nil {
		app.Idle.StopAll()
	}
	writeSuccess(w, map[string]string{"status": "stopped"})
}
