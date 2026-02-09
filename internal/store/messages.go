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
	FolderID       int64     `json:"folder_id"`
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
	Flags          string    `json:"flags"`
	Seen           bool      `json:"seen"`
	Starred        bool      `json:"starred"`
	Answered       bool      `json:"answered"`
	Deleted        bool      `json:"deleted"`
	Draft          bool      `json:"draft"`
	RawHeader      string    `json:"raw_header,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	// Computed fields for display
	AccountColor string `json:"account_color,omitempty"`
	FolderName   string `json:"folder_name,omitempty"`
	LabelIDs     []int  `json:"label_ids,omitempty"`
}

// Folder represents an IMAP folder/mailbox.
type Folder struct {
	ID           int64  `json:"id"`
	AccountID    string `json:"account_id"`
	Name         string `json:"name"`
	RemoteName   string `json:"remote_name"`
	FolderType   string `json:"folder_type"` // inbox, sent, drafts, trash, spam, archive, custom
	UIDValidity  uint32 `json:"uidvalidity"`
	UIDNext      uint32 `json:"uidnext"`
	MessageCount int    `json:"message_count"`
	UnreadCount  int    `json:"unread_count"`
}

// UpsertFolder creates or updates a folder.
func (db *DB) UpsertFolder(f *Folder) (int64, error) {
	res, err := db.conn.Exec(`
		INSERT INTO folders (account_id, name, remote_name, folder_type, uidvalidity, uidnext, message_count, unread_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(account_id, remote_name) DO UPDATE SET
			name=excluded.name, folder_type=excluded.folder_type,
			uidvalidity=excluded.uidvalidity, uidnext=excluded.uidnext,
			message_count=excluded.message_count, unread_count=excluded.unread_count`,
		f.AccountID, f.Name, f.RemoteName, f.FolderType,
		f.UIDValidity, f.UIDNext, f.MessageCount, f.UnreadCount,
	)
	if err != nil {
		return 0, fmt.Errorf("upserting folder: %w", err)
	}

	id, _ := res.LastInsertId()
	if id == 0 {
		err = db.conn.QueryRow("SELECT id FROM folders WHERE account_id = ? AND remote_name = ?",
			f.AccountID, f.RemoteName).Scan(&id)
	}
	return id, err
}

// ListFolders returns all folders for an account.
func (db *DB) ListFolders(accountID string) ([]Folder, error) {
	rows, err := db.conn.Query(`
		SELECT id, account_id, name, remote_name, folder_type, uidvalidity, uidnext, message_count, unread_count
		FROM folders WHERE account_id = ? ORDER BY
			CASE folder_type
				WHEN 'inbox' THEN 1
				WHEN 'starred' THEN 2
				WHEN 'sent' THEN 3
				WHEN 'drafts' THEN 4
				WHEN 'archive' THEN 5
				WHEN 'spam' THEN 6
				WHEN 'trash' THEN 7
				ELSE 8
			END, name`, accountID)
	if err != nil {
		return nil, fmt.Errorf("listing folders: %w", err)
	}
	defer rows.Close()

	var folders []Folder
	for rows.Next() {
		var f Folder
		if err := rows.Scan(&f.ID, &f.AccountID, &f.Name, &f.RemoteName,
			&f.FolderType, &f.UIDValidity, &f.UIDNext,
			&f.MessageCount, &f.UnreadCount); err != nil {
			return nil, fmt.Errorf("scanning folder: %w", err)
		}
		folders = append(folders, f)
	}
	return folders, rows.Err()
}

// GetFolder returns a single folder by ID.
func (db *DB) GetFolder(id int64) (*Folder, error) {
	f := &Folder{}
	err := db.conn.QueryRow(`
		SELECT id, account_id, name, remote_name, folder_type, uidvalidity, uidnext, message_count, unread_count
		FROM folders WHERE id = ?`, id).Scan(
		&f.ID, &f.AccountID, &f.Name, &f.RemoteName,
		&f.FolderType, &f.UIDValidity, &f.UIDNext,
		&f.MessageCount, &f.UnreadCount,
	)
	if err != nil {
		return nil, fmt.Errorf("getting folder: %w", err)
	}
	return f, nil
}

// GetFolderByName returns a folder by account and remote name.
func (db *DB) GetFolderByName(accountID, remoteName string) (*Folder, error) {
	f := &Folder{}
	err := db.conn.QueryRow(`
		SELECT id, account_id, name, remote_name, folder_type, uidvalidity, uidnext, message_count, unread_count
		FROM folders WHERE account_id = ? AND remote_name = ?`, accountID, remoteName).Scan(
		&f.ID, &f.AccountID, &f.Name, &f.RemoteName,
		&f.FolderType, &f.UIDValidity, &f.UIDNext,
		&f.MessageCount, &f.UnreadCount,
	)
	if err != nil {
		return nil, fmt.Errorf("getting folder by name: %w", err)
	}
	return f, nil
}

// InsertMessage inserts a new email message.
func (db *DB) InsertMessage(m *Message) (int64, error) {
	res, err := db.conn.Exec(`
		INSERT OR IGNORE INTO messages (
			account_id, folder_id, uid, message_id, in_reply_to,
			subject, from_name, from_address, to_list, cc_list, bcc_list,
			date, snippet, body_text, body_html, has_attachments, size,
			flags, seen, starred, answered, deleted, draft, raw_header
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.AccountID, m.FolderID, m.UID, m.MessageID, m.InReplyTo,
		m.Subject, m.FromName, m.FromAddress, m.ToList, m.CcList, m.BccList,
		m.Date, m.Snippet, m.BodyText, m.BodyHTML, m.HasAttachments, m.Size,
		m.Flags, m.Seen, m.Starred, m.Answered, m.Deleted, m.Draft, m.RawHeader,
	)
	if err != nil {
		return 0, fmt.Errorf("inserting message: %w", err)
	}
	return res.LastInsertId()
}

// MessageQuery defines parameters for listing messages.
type MessageQuery struct {
	AccountID string
	FolderID  int64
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
	if q.FolderID > 0 {
		conditions = append(conditions, "m.folder_id = ?")
		args = append(args, q.FolderID)
	}
	if q.Unread != nil {
		if *q.Unread {
			conditions = append(conditions, "m.seen = 0")
		} else {
			conditions = append(conditions, "m.seen = 1")
		}
	}
	if q.Starred != nil && *q.Starred {
		conditions = append(conditions, "m.starred = 1")
	}
	if q.LabelID > 0 {
		conditions = append(conditions, "m.id IN (SELECT message_id FROM message_labels WHERE label_id = ?)")
		args = append(args, q.LabelID)
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	// If searching, use FTS5
	if q.Search != "" {
		where = fmt.Sprintf(`
			WHERE m.id IN (SELECT rowid FROM messages_fts WHERE messages_fts MATCH ?)
			%s`, func() string {
			if len(conditions) > 0 {
				return "AND " + strings.Join(conditions, " AND ")
			}
			return ""
		}())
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
		SELECT m.id, m.account_id, m.folder_id, m.uid, m.message_id, m.in_reply_to,
			   m.subject, m.from_name, m.from_address, m.to_list, m.cc_list, m.bcc_list,
			   m.date, m.snippet, m.has_attachments, m.size, m.flags,
			   m.seen, m.starred, m.answered, m.deleted, m.draft, m.created_at,
			   COALESCE(a.color, '#4A90D9') as account_color,
			   COALESCE(f.name, '') as folder_name
		FROM messages m
		LEFT JOIN accounts a ON a.id = m.account_id
		LEFT JOIN folders f ON f.id = m.folder_id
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
			&m.ID, &m.AccountID, &m.FolderID, &m.UID, &msgID, &inReplyTo,
			&m.Subject, &m.FromName, &m.FromAddress, &m.ToList, &m.CcList, &m.BccList,
			&m.Date, &m.Snippet, &m.HasAttachments, &m.Size, &m.Flags,
			&m.Seen, &m.Starred, &m.Answered, &m.Deleted, &m.Draft, &m.CreatedAt,
			&m.AccountColor, &m.FolderName,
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
		SELECT m.id, m.account_id, m.folder_id, m.uid, m.message_id, m.in_reply_to,
			   m.subject, m.from_name, m.from_address, m.to_list, m.cc_list, m.bcc_list,
			   m.date, m.snippet, m.body_text, m.body_html, m.has_attachments, m.size,
			   m.flags, m.seen, m.starred, m.answered, m.deleted, m.draft, m.raw_header,
			   m.created_at,
			   COALESCE(a.color, '#4A90D9') as account_color
		FROM messages m
		LEFT JOIN accounts a ON a.id = m.account_id
		WHERE m.id = ?`, id).Scan(
		&m.ID, &m.AccountID, &m.FolderID, &m.UID, &msgID, &inReplyTo,
		&m.Subject, &m.FromName, &m.FromAddress, &m.ToList, &m.CcList, &m.BccList,
		&m.Date, &m.Snippet, &m.BodyText, &m.BodyHTML, &m.HasAttachments, &m.Size,
		&m.Flags, &m.Seen, &m.Starred, &m.Answered, &m.Deleted, &m.Draft, &m.RawHeader,
		&m.CreatedAt, &m.AccountColor,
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

// UpdateMessageFlags updates the flag fields of a message.
func (db *DB) UpdateMessageFlags(id int64, seen, starred, answered, deleted, draft bool) error {
	_, err := db.conn.Exec(`
		UPDATE messages SET seen=?, starred=?, answered=?, deleted=?, draft=?
		WHERE id=?`, seen, starred, answered, deleted, draft, id)
	return err
}

// MarkSeen marks a message as read or unread.
func (db *DB) MarkSeen(id int64, seen bool) error {
	_, err := db.conn.Exec("UPDATE messages SET seen = ? WHERE id = ?", seen, id)
	return err
}

// MarkStarred toggles the starred flag.
func (db *DB) MarkStarred(id int64, starred bool) error {
	_, err := db.conn.Exec("UPDATE messages SET starred = ? WHERE id = ?", starred, id)
	return err
}

// DeleteMessage soft-deletes or hard-deletes a message.
func (db *DB) DeleteMessage(id int64, hard bool) error {
	if hard {
		_, err := db.conn.Exec("DELETE FROM messages WHERE id = ?", id)
		return err
	}
	_, err := db.conn.Exec("UPDATE messages SET deleted = 1 WHERE id = ?", id)
	return err
}

// MoveMessage moves a message to a different folder.
func (db *DB) MoveMessage(id, targetFolderID int64) error {
	_, err := db.conn.Exec("UPDATE messages SET folder_id = ? WHERE id = ?", targetFolderID, id)
	return err
}

// GetMaxUID returns the highest UID in a folder.
func (db *DB) GetMaxUID(folderID int64) (uint32, error) {
	var maxUID sql.NullInt64
	err := db.conn.QueryRow("SELECT MAX(uid) FROM messages WHERE folder_id = ?", folderID).Scan(&maxUID)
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
		SELECT id, account_id, folder_id, uid, message_id, in_reply_to,
			   subject, from_name, from_address, to_list, cc_list, bcc_list,
			   date, snippet, has_attachments, size, seen, starred, created_at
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
			&m.ID, &m.AccountID, &m.FolderID, &m.UID, &msgID, &inReplyTo,
			&m.Subject, &m.FromName, &m.FromAddress, &m.ToList, &m.CcList, &m.BccList,
			&m.Date, &m.Snippet, &m.HasAttachments, &m.Size,
			&m.Seen, &m.Starred, &m.CreatedAt,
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

// UpdateFolderCounts recalculates message and unread counts for a folder.
func (db *DB) UpdateFolderCounts(folderID int64) error {
	_, err := db.conn.Exec(`
		UPDATE folders SET
			message_count = (SELECT COUNT(*) FROM messages WHERE folder_id = ? AND deleted = 0),
			unread_count = (SELECT COUNT(*) FROM messages WHERE folder_id = ? AND seen = 0 AND deleted = 0)
		WHERE id = ?`, folderID, folderID, folderID)
	return err
}
