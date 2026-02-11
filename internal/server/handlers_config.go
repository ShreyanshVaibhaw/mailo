package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"mailo/internal/store"
)

func (app *App) handleGetTheme(w http.ResponseWriter, r *http.Request) {
	theme, err := app.DB.GetConfig("theme")
	if err != nil || theme == "" {
		theme = "light"
	}
	writeSuccess(w, map[string]string{"theme": theme})
}

func (app *App) handleSetTheme(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Theme string `json:"theme"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Theme == "" {
		writeError(w, http.StatusBadRequest, "theme is required")
		return
	}

	if err := app.DB.SetConfig("theme", req.Theme); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save theme")
		return
	}

	writeSuccess(w, map[string]string{"theme": req.Theme})
}

func (app *App) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	val, err := app.DB.GetConfig(key)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get config")
		return
	}
	writeSuccess(w, map[string]string{"key": key, "value": val})
}

func (app *App) handleSetConfig(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	var req struct {
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := app.DB.SetConfig(key, req.Value); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save config")
		return
	}

	// Reload auto-lock timeout if changed
	if key == "auto_lock_minutes" {
		app.LoadAutoLockTimeout()
	}

	writeSuccess(w, map[string]string{"key": key, "value": req.Value})
}

func (app *App) handleListLabels(w http.ResponseWriter, r *http.Request) {
	labels, err := app.DB.ListLabels()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list labels")
		return
	}
	if labels == nil {
		labels = []store.Label{}
	}
	writeSuccess(w, labels)
}

func (app *App) handleCreateLabel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Color == "" {
		req.Color = "#6C757D"
	}

	label, err := app.DB.CreateLabel(req.Name, req.Color)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create label")
		return
	}

	writeJSON(w, http.StatusCreated, label)
}

func (app *App) handleUpdateLabel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid label ID")
		return
	}

	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := app.DB.UpdateLabel(id, req.Name, req.Color); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update label")
		return
	}

	writeSuccess(w, map[string]string{"status": "updated"})
}

func (app *App) handleDeleteLabel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid label ID")
		return
	}

	if err := app.DB.DeleteLabel(id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete label")
		return
	}

	writeSuccess(w, map[string]string{"status": "deleted"})
}

func (app *App) handleAssignLabels(w http.ResponseWriter, r *http.Request) {
	msgID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	var req struct {
		LabelIDs []int `json:"label_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	for _, lid := range req.LabelIDs {
		app.DB.AddLabelToMessage(msgID, lid)
	}

	writeSuccess(w, map[string]string{"status": "assigned"})
}

func (app *App) handleRemoveLabelFromMessage(w http.ResponseWriter, r *http.Request) {
	msgID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	labelID, err := strconv.Atoi(chi.URLParam(r, "labelId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid label ID")
		return
	}

	if err := app.DB.RemoveLabelFromMessage(msgID, labelID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove label")
		return
	}

	writeSuccess(w, map[string]string{"status": "removed"})
}
