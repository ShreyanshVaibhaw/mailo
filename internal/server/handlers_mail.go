package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/emersion/go-imap/v2"
	"github.com/go-chi/chi/v5"

	mailpkg "github.com/user/mailo/internal/mail"
	"github.com/user/mailo/internal/store"
)

func (app *App) handleListMessages(w http.ResponseWriter, r *http.Request) {
	q := &store.MessageQuery{}

	q.AccountID = r.URL.Query().Get("account_id")
	if fid := r.URL.Query().Get("folder_id"); fid != "" {
		if id, err := strconv.ParseInt(fid, 10, 64); err == nil {
			q.FolderID = id
		}
	}
	q.Search = r.URL.Query().Get("search")
	if lid := r.URL.Query().Get("label_id"); lid != "" {
		if id, err := strconv.Atoi(lid); err == nil {
			q.LabelID = id
		}
	}
	if unread := r.URL.Query().Get("unread"); unread != "" {
		v := unread == "true" || unread == "1"
		q.Unread = &v
	}
	if starred := r.URL.Query().Get("starred"); starred != "" {
		v := starred == "true" || starred == "1"
		q.Starred = &v
	}

	q.Offset, _ = strconv.Atoi(r.URL.Query().Get("offset"))
	q.Limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))
	if q.Limit <= 0 {
		q.Limit = app.Config.DefaultPageSize
	}

	messages, total, err := app.DB.ListMessages(q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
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
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	// Auto-mark as read
	if !msg.Seen {
		app.DB.MarkSeen(id, true)
		msg.Seen = true

		// Update on IMAP server too
		go func() {
			acct, err := app.DB.GetAccount(msg.AccountID)
			if err != nil {
				return
			}
			folder, err := app.DB.GetFolder(msg.FolderID)
			if err != nil {
				return
			}
			cred, err := app.Keyring.Retrieve(acct.ID)
			if err != nil {
				return
			}
			app.IMAP.UpdateFlags(acct, folder.RemoteName, msg.UID,
				[]imap.Flag{imap.FlagSeen}, true, cred.Username, cred.Password)
		}()
	}

	// Include labels
	labels, _ := app.DB.GetMessageLabels(id)
	if labels == nil {
		labels = []store.Label{}
	}

	// Include attachments list
	attachments, _ := app.DB.ListAttachments(id)
	if attachments == nil {
		attachments = []store.Attachment{}
	}

	writeSuccess(w, map[string]interface{}{
		"message":     msg,
		"labels":      labels,
		"attachments": attachments,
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

	if err := app.DB.MarkSeen(id, req.Read); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, map[string]interface{}{"read": req.Read})
}

func (app *App) handleMarkStarred(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, map[string]interface{}{"starred": req.Starred})
}

func (app *App) handleMoveMessage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	var req struct {
		FolderID int64 `json:"folder_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := app.DB.MoveMessage(id, req.FolderID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, map[string]string{"status": "moved"})
}

func (app *App) handleDeleteMessage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	hard := r.URL.Query().Get("hard") == "true"
	if err := app.DB.DeleteMessage(id, hard); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, map[string]string{"status": "deleted"})
}

func (app *App) handleGetThread(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	msg, err := app.DB.GetMessage(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	thread, err := app.DB.GetThread(msg.MessageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if thread == nil {
		thread = []store.Message{}
	}

	writeSuccess(w, thread)
}

func (app *App) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AccountID   string              `json:"account_id"`
		To          []mailpkg.Address   `json:"to"`
		Cc          []mailpkg.Address   `json:"cc"`
		Bcc         []mailpkg.Address   `json:"bcc"`
		Subject     string              `json:"subject"`
		BodyText    string              `json:"body_text"`
		BodyHTML    string              `json:"body_html"`
		InReplyTo   string              `json:"in_reply_to"`
		References  string              `json:"references"`
		Attachments []attachmentPayload `json:"attachments"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	acct, err := app.DB.GetAccount(req.AccountID)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}

	cred, err := app.Keyring.Retrieve(req.AccountID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "credentials not found")
		return
	}

	// Build outgoing message
	outgoing := &mailpkg.OutgoingMessage{
		From:       mailpkg.Address{Name: acct.Name, Address: acct.Email},
		To:         req.To,
		Cc:         req.Cc,
		Bcc:        req.Bcc,
		Subject:    req.Subject,
		BodyText:   req.BodyText,
		BodyHTML:   req.BodyHTML,
		InReplyTo:  req.InReplyTo,
		References: req.References,
	}

	for _, att := range req.Attachments {
		outgoing.Attachments = append(outgoing.Attachments, mailpkg.OutgoingAttachment{
			Filename:    att.Filename,
			ContentType: att.ContentType,
			Data:        att.Data,
		})
	}

	// Send via SMTP
	if err := app.SMTP.Send(acct.SMTPHost, acct.SMTPPort, cred.Username, cred.Password, outgoing); err != nil {
		writeError(w, http.StatusBadGateway, "failed to send: "+err.Error())
		return
	}

	writeSuccess(w, map[string]string{"status": "sent"})
}

type attachmentPayload struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Data        []byte `json:"data"` // base64-decoded by JSON unmarshaler
}

func (app *App) handleListAttachments(w http.ResponseWriter, r *http.Request) {
	messageID, err := strconv.ParseInt(chi.URLParam(r, "messageId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid message ID")
		return
	}

	attachments, err := app.DB.ListAttachments(messageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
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
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	w.Header().Set("Content-Type", att.ContentType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+att.Filename+"\"")
	w.Header().Set("Content-Length", strconv.Itoa(len(att.Data)))
	w.Write(att.Data)
}
