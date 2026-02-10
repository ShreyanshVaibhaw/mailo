package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Message represents an email message.
type Message struct {
	ID             int64     `json:"id"`
	AccountID      string    `json:"account_id"`
	Folder         string    `json:"folder"`
	UID            uint32    `json:"uid"`
	MessageID      string    `json:"message_id,omitempty"`
	InReplyTo      string    `json:"in_reply_to,omitempty"`
	Subject        string    `json:"subject"`
	FromName       string    `json:"from_name"`
	FromAddress    string    `json:"from_address"`
	ToList         string    `json:"to_list"`
	CcList         string    `json:"cc_list"`
	BccList        string    `json:"bcc_list"`
	Date           time.Time `json:"date"`
	Snippet        string    `json:"snippet"`
	BodyText       string    `json:"body_text,omitempty"`
	BodyHTML       string    `json:"body_html,omitempty"`
	HasAttachments bool      `json:"has_attachments"`
	Size           int       `json:"size"`
	IsRead         bool      `json:"is_read"`
	IsStarred      bool      `json:"is_starred"`
	IsDeleted      bool      `json:"is_deleted"`
	CreatedAt      time.Time `json:"created_at"`
	// Computed fields for display
	AccountColor string `json:"account_color,omitempty"`
}

// InsertMessage inserts a new email message.
func (db *DB) InsertMessage(m *Message) (int64, error) {
	res, err := db.conn.Exec(`
		INSERT OR IGNORE INTO messages (
			account_id, folder, uid, message_id, in_reply_to,
			subject, from_name, from_address, to_list, cc_list, bcc_list,
			date, snippet, body_text, body_html, has_attachments, size,
			is_read, is_starred, is_deleted
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.AccountID, m.Folder, m.UID, m.MessageID, m.InReplyTo,
		m.Subject, m.FromName, m.FromAddress, m.ToList, m.CcList, m.BccList,
		m.Date, m.Snippet, m.BodyText, m.BodyHTML, m.HasAttachments, m.Size,
		m.IsRead, m.IsStarred, m.IsDeleted,
	)
	if err != nil {
		return 0, fmt.Errorf("inserting message: %w", err)
	}
	return res.LastInsertId()
}

// MessageQuery defines parameters for listing messages.
type MessageQuery struct {
	AccountID string
	Folder    string
	Search    string
	LabelID   int
	Unread    *bool
	Starred   *bool
	Offset    int
	Limit     int
}

// ListMessages returns messages matching the query.
func (db *DB) ListMessages(q *MessageQuery) ([]Message, int, error) {
	var conditions []string
	var args []interface{}

	if q.AccountID != "" {
		conditions = append(conditions, "m.account_id = ?")
		args = append(args, q.AccountID)
	}
	if q.Folder != "" {
		conditions = append(conditions, "m.folder = ?")
		args = append(args, q.Folder)
	}
	if q.Unread != nil {
		if *q.Unread {
			conditions = append(conditions, "m.is_read = 0")
		} else {
			conditions = append(conditions, "m.is_read = 1")
		}
	}
	if q.Starred != nil && *q.Starred {
		conditions = append(conditions, "m.is_starred = 1")
	}
	if q.LabelID > 0 {
		conditions = append(conditions, "m.id IN (SELECT message_id FROM message_labels WHERE label_id = ?)")
		args = append(args, q.LabelID)
	}

	// Exclude soft-deleted messages by default
	conditions = append(conditions, "m.is_deleted = 0")

	where := "WHERE " + strings.Join(conditions, " AND ")

	// If searching, use FTS5
	if q.Search != "" {
		where = fmt.Sprintf(`
			WHERE m.id IN (SELECT rowid FROM messages_fts WHERE messages_fts MATCH ?)
			AND %s`, strings.Join(conditions, " AND "))
		args = append([]interface{}{q.Search}, args...)
	}

	// Count total
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM messages m %s", where)
	if err := db.conn.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting messages: %w", err)
	}

	// Fetch page
	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT m.id, m.account_id, m.folder, m.uid, m.message_id, m.in_reply_to,
			   m.subject, m.from_name, m.from_address, m.to_list, m.cc_list, m.bcc_list,
			   m.date, m.snippet, m.has_attachments, m.size,
			   m.is_read, m.is_starred, m.is_deleted, m.created_at,
			   COALESCE(a.color, '#4A90D9') as account_color
		FROM messages m
		LEFT JOIN accounts a ON a.id = m.account_id
		%s
		ORDER BY m.date DESC
		LIMIT ? OFFSET ?`, where)

	args = append(args, limit, q.Offset)
	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("listing messages: %w", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		var msgID, inReplyTo sql.NullString

		if err := rows.Scan(
			&m.ID, &m.AccountID, &m.Folder, &m.UID, &msgID, &inReplyTo,
			&m.Subject, &m.FromName, &m.FromAddress, &m.ToList, &m.CcList, &m.BccList,
			&m.Date, &m.Snippet, &m.HasAttachments, &m.Size,
			&m.IsRead, &m.IsStarred, &m.IsDeleted, &m.CreatedAt,
			&m.AccountColor,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning message: %w", err)
		}

		if msgID.Valid {
			m.MessageID = msgID.String
		}
		if inReplyTo.Valid {
			m.InReplyTo = inReplyTo.String
		}
		messages = append(messages, m)
	}
	return messages, total, rows.Err()
}

// GetMessage returns a single message with full body.
func (db *DB) GetMessage(id int64) (*Message, error) {
	m := &Message{}
	var msgID, inReplyTo sql.NullString

	err := db.conn.QueryRow(`
		SELECT m.id, m.account_id, m.folder, m.uid, m.message_id, m.in_reply_to,
			   m.subject, m.from_name, m.from_address, m.to_list, m.cc_list, m.bcc_list,
			   m.date, m.snippet, m.body_text, m.body_html, m.has_attachments, m.size,
			   m.is_read, m.is_starred, m.is_deleted, m.created_at,
			   COALESCE(a.color, '#4A90D9') as account_color
		FROM messages m
		LEFT JOIN accounts a ON a.id = m.account_id
		WHERE m.id = ?`, id).Scan(
		&m.ID, &m.AccountID, &m.Folder, &m.UID, &msgID, &inReplyTo,
		&m.Subject, &m.FromName, &m.FromAddress, &m.ToList, &m.CcList, &m.BccList,
		&m.Date, &m.Snippet, &m.BodyText, &m.BodyHTML, &m.HasAttachments, &m.Size,
		&m.IsRead, &m.IsStarred, &m.IsDeleted, &m.CreatedAt, &m.AccountColor,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("message not found: %d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("getting message: %w", err)
	}

	if msgID.Valid {
		m.MessageID = msgID.String
	}
	if inReplyTo.Valid {
		m.InReplyTo = inReplyTo.String
	}
	return m, nil
}

// MarkRead marks a message as read or unread.
func (db *DB) MarkRead(id int64, read bool) error {
	_, err := db.conn.Exec("UPDATE messages SET is_read = ? WHERE id = ?", read, id)
	return err
}

// MarkStarred toggles the starred flag.
func (db *DB) MarkStarred(id int64, starred bool) error {
	_, err := db.conn.Exec("UPDATE messages SET is_starred = ? WHERE id = ?", starred, id)
	return err
}

// DeleteMessage soft-deletes or hard-deletes a message.
func (db *DB) DeleteMessage(id int64, hard bool) error {
	if hard {
		_, err := db.conn.Exec("DELETE FROM messages WHERE id = ?", id)
		return err
	}
	_, err := db.conn.Exec("UPDATE messages SET is_deleted = 1 WHERE id = ?", id)
	return err
}

// MoveMessage moves a message to a different folder.
func (db *DB) MoveMessage(id int64, folder string) error {
	_, err := db.conn.Exec("UPDATE messages SET folder = ? WHERE id = ?", folder, id)
	return err
}

// GetMaxUID returns the highest UID in a folder for an account.
func (db *DB) GetMaxUID(accountID, folder string) (uint32, error) {
	var maxUID sql.NullInt64
	err := db.conn.QueryRow("SELECT MAX(uid) FROM messages WHERE account_id = ? AND folder = ?", accountID, folder).Scan(&maxUID)
	if err != nil {
		return 0, err
	}
	if !maxUID.Valid {
		return 0, nil
	}
	return uint32(maxUID.Int64), nil
}

// GetThread returns messages in the same conversation thread.
func (db *DB) GetThread(messageID string) ([]Message, error) {
	if messageID == "" {
		return nil, nil
	}

	rows, err := db.conn.Query(`
		SELECT id, account_id, folder, uid, message_id, in_reply_to,
			   subject, from_name, from_address, to_list, cc_list, bcc_list,
			   date, snippet, has_attachments, size, is_read, is_starred, created_at
		FROM messages
		WHERE message_id = ? OR in_reply_to = ?
		ORDER BY date ASC`, messageID, messageID)
	if err != nil {
		return nil, fmt.Errorf("getting thread: %w", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		var msgID, inReplyTo sql.NullString
		if err := rows.Scan(
			&m.ID, &m.AccountID, &m.Folder, &m.UID, &msgID, &inReplyTo,
			&m.Subject, &m.FromName, &m.FromAddress, &m.ToList, &m.CcList, &m.BccList,
			&m.Date, &m.Snippet, &m.HasAttachments, &m.Size,
			&m.IsRead, &m.IsStarred, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning thread message: %w", err)
		}
		if msgID.Valid {
			m.MessageID = msgID.String
		}
		if inReplyTo.Valid {
			m.InReplyTo = inReplyTo.String
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}
