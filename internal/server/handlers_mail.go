package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/go-chi/chi/v5"

	"mailo/internal/mail"
	"mailo/internal/store"
)

func (app *App) handleListMessages(w http.ResponseWriter, r *http.Request) {
	q := &store.MessageQuery{
		AccountID: r.URL.Query().Get("account_id"),
		Folder:    r.URL.Query().Get("folder"),
		Search:    r.URL.Query().Get("search"),
	}

	if offset, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil {
		q.Offset = offset
	}
	if limit, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil {
		q.Limit = limit
	}
	if labelID, err := strconv.Atoi(r.URL.Query().Get("label_id")); err == nil {
		q.LabelID = labelID
	}
	if r.URL.Query().Get("unread") == "true" {
		unread := true
		q.Unread = &unread
	}
	if r.URL.Query().Get("starred") == "true" {
		starred := true
		q.Starred = &starred
	}

	messages, total, err := app.DB.ListMessages(q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list messages")
		return
	}
	if messages == nil {
		messages = []store.Message{}
	}

	writeSuccess(w, map[string]interface{}{
		"messages": messages,
		"total":    total,
		"offset":   q.Offset,
		"limit":    q.Limit,
	})
}

func (app *App) handleGetMessage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	msg, err := app.DB.GetMessage(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "message not found")
		return
	}

	attachments, _ := app.DB.ListAttachments(id)
	labels, _ := app.DB.GetMessageLabels(id)

	if attachments == nil {
		attachments = []store.Attachment{}
	}
	if labels == nil {
		labels = []store.Label{}
	}

	writeSuccess(w, map[string]interface{}{
		"message":     msg,
		"attachments": attachments,
		"labels":      labels,
	})
}

func (app *App) handleMarkRead(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	var req struct {
		Read bool `json:"read"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := app.DB.MarkRead(id, req.Read); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update message")
		return
	}

	writeSuccess(w, map[string]bool{"read": req.Read})
}

func (app *App) handleMarkStar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	var req struct {
		Starred bool `json:"starred"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := app.DB.MarkStarred(id, req.Starred); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update message")
		return
	}

	writeSuccess(w, map[string]bool{"starred": req.Starred})
}

func (app *App) handleDeleteMessage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	hard := r.URL.Query().Get("hard") == "true"
	if err := app.DB.DeleteMessage(id, hard); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete message")
		return
	}

	writeSuccess(w, map[string]string{"status": "deleted"})
}

func (app *App) handleBulkDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs  []int64 `json:"ids"`
		Hard bool    `json:"hard"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(req.IDs) == 0 {
		writeError(w, http.StatusBadRequest, "no message IDs provided")
		return
	}

	for _, id := range req.IDs {
		app.DB.DeleteMessage(id, req.Hard)
	}

	writeSuccess(w, map[string]int{"deleted": len(req.IDs)})
}

func (app *App) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountID string   `json:"account_id"`
		To        []string `json:"to"`
		Cc        []string `json:"cc"`
		Bcc       []string `json:"bcc"`
		Subject   string   `json:"subject"`
		BodyText  string   `json:"body_text"`
		BodyHTML  string   `json:"body_html"`
		InReplyTo string   `json:"in_reply_to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.AccountID == "" || len(req.To) == 0 {
		writeError(w, http.StatusBadRequest, "account_id and to are required")
		return
	}

	acct, err := app.DB.GetAccount(req.AccountID)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}

	cred, err := app.Keyring.Retrieve(req.AccountID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "no credentials for account")
		return
	}

	outgoing := &mail.OutgoingMessage{
		From:      acct.Email,
		To:        req.To,
		Cc:        req.Cc,
		Bcc:       req.Bcc,
		Subject:   req.Subject,
		BodyText:  req.BodyText,
		BodyHTML:  req.BodyHTML,
		InReplyTo: req.InReplyTo,
	}

	if err := mail.SendSMTP(acct.SMTPHost, acct.SMTPPort, cred.Username, cred.Password, outgoing); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to send: "+err.Error())
		return
	}

	writeSuccess(w, map[string]string{"status": "sent"})
}

func (app *App) handleListAttachments(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	attachments, err := app.DB.ListAttachments(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list attachments")
		return
	}
	if attachments == nil {
		attachments = []store.Attachment{}
	}

	writeSuccess(w, attachments)
}

func (app *App) handleGetAttachment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid attachment ID")
		return
	}

	att, err := app.DB.GetAttachment(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "attachment not found")
		return
	}

	// Read from disk
	attPath := filepath.Join(app.DataDir, "attachments", fmt.Sprintf("%d", id))
	data, err := os.ReadFile(attPath)
	if err != nil {
		// Fall back to DB blob
		if att.Data != nil {
			data = att.Data
		} else {
			writeError(w, http.StatusNotFound, "attachment data not found")
			return
		}
	}

	w.Header().Set("Content-Type", att.ContentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", att.Filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Write(data)
}
