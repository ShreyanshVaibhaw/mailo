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

func (app *App) handleDeleteLabel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid label ID")
		return
	}

	if err := app.DB.DeleteLabel(idInt); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete label")
		return
	}

	writeSuccess(w, map[string]string{"status": "deleted"})
}
