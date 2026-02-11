package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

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
	if r.URL.Query().Get("has_attachments") == "true" {
		att := true
		q.HasAttachments = &att
	}
	if r.URL.Query().Get("deleted") == "true" {
		del := true
		q.Deleted = &del
	}
	if since := r.URL.Query().Get("since"); since != "" {
		if t, err := time.Parse(time.RFC3339, since); err == nil {
			q.Since = &t
		}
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

func (app *App) handleUndeleteMessage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	if err := app.DB.UndeleteMessage(id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to restore message")
		return
	}

	writeSuccess(w, map[string]string{"status": "restored"})
}

func (app *App) handleMoveMessage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	var req struct {
		Folder string `json:"folder"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Folder == "" {
		writeError(w, http.StatusBadRequest, "folder is required")
		return
	}

	if err := app.DB.MoveMessage(id, req.Folder); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to move message")
		return
	}

	writeSuccess(w, map[string]string{"status": "moved", "folder": req.Folder})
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

func (app *App) handleBulkRead(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs  []int64 `json:"ids"`
		Read bool    `json:"read"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := app.DB.BulkMarkRead(req.IDs, req.Read); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update messages")
		return
	}
	writeSuccess(w, map[string]int{"updated": len(req.IDs)})
}

func (app *App) handleBulkMove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs    []int64 `json:"ids"`
		Folder string  `json:"folder"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Folder == "" {
		writeError(w, http.StatusBadRequest, "folder is required")
		return
	}
	if err := app.DB.BulkMove(req.IDs, req.Folder); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to move messages")
		return
	}
	writeSuccess(w, map[string]int{"moved": len(req.IDs)})
}

func (app *App) handleBulkStar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs     []int64 `json:"ids"`
		Starred bool    `json:"starred"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := app.DB.BulkStar(req.IDs, req.Starred); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update messages")
		return
	}
	writeSuccess(w, map[string]int{"updated": len(req.IDs)})
}

func (app *App) handleBulkLabels(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs      []int64 `json:"ids"`
		LabelIDs []int   `json:"label_ids"`
		Action   string  `json:"action"` // "add" or "remove"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	for _, msgID := range req.IDs {
		for _, lblID := range req.LabelIDs {
			if req.Action == "remove" {
				app.DB.RemoveLabelFromMessage(msgID, lblID)
			} else {
				app.DB.AddLabelToMessage(msgID, lblID)
			}
		}
	}

	writeSuccess(w, map[string]int{"updated": len(req.IDs)})
}

func (app *App) handleMarkAllRead(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountID string `json:"account_id"`
		Folder    string `json:"folder"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	count, err := app.DB.MarkAllRead(req.AccountID, req.Folder)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to mark all read")
		return
	}

	writeSuccess(w, map[string]int64{"updated": count})
}

func (app *App) handleEmptyTrash(w http.ResponseWriter, r *http.Request) {
	count, err := app.DB.EmptyFolder("", "[Gmail]/Trash")
	if err != nil {
		// Try standard folder name
		count, err = app.DB.EmptyFolder("", "Trash")
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to empty trash")
		return
	}
	writeSuccess(w, map[string]int64{"deleted": count})
}

func (app *App) handleEmptySpam(w http.ResponseWriter, r *http.Request) {
	count, err := app.DB.EmptyFolder("", "[Gmail]/Spam")
	if err != nil {
		count, err = app.DB.EmptyFolder("", "Spam")
	}
	if err != nil {
		count, err = app.DB.EmptyFolder("", "Junk")
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to empty spam")
		return
	}
	writeSuccess(w, map[string]int64{"deleted": count})
}

func (app *App) handleGetStats(w http.ResponseWriter, r *http.Request) {
	unread, _ := app.DB.GetUnreadCount()
	msgCount, totalSize, _ := app.DB.GetStorageStats()
	writeSuccess(w, map[string]interface{}{
		"unread_count":   unread,
		"message_count":  msgCount,
		"total_size":     totalSize,
	})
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
		if att.Data != nil {
			data = att.Data
		} else {
			writeError(w, http.StatusNotFound, "attachment data not found")
			return
		}
	}

	// Decrypt if encrypted
	if app.DB.Decrypt != nil && len(data) > 0 {
		dec, err := app.DB.Decrypt(data)
		if err == nil {
			data = dec
		}
	}

	w.Header().Set("Content-Type", att.ContentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", att.Filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Write(data)
}
