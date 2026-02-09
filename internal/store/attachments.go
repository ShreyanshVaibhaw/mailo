package store

import (
	"fmt"
	"time"
)

// Attachment represents a file attached to an email.
type Attachment struct {
	ID          int64     `json:"id"`
	MessageID   int64     `json:"message_id"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"content_type"`
	Size        int       `json:"size"`
	ContentID   string    `json:"content_id,omitempty"` // for inline images
	Data        []byte    `json:"-"`                     // not included in JSON listings
	CreatedAt   time.Time `json:"created_at"`
}

// InsertAttachment stores an attachment for a message.
func (db *DB) InsertAttachment(a *Attachment) (int64, error) {
	res, err := db.conn.Exec(`
		INSERT INTO attachments (message_id, filename, content_type, size, content_id, data)
		VALUES (?, ?, ?, ?, ?, ?)`,
		a.MessageID, a.Filename, a.ContentType, a.Size, a.ContentID, a.Data)
	if err != nil {
		return 0, fmt.Errorf("inserting attachment: %w", err)
	}
	return res.LastInsertId()
}

// ListAttachments returns all attachments for a message (without data).
func (db *DB) ListAttachments(messageID int64) ([]Attachment, error) {
	rows, err := db.conn.Query(`
		SELECT id, message_id, filename, content_type, size, content_id, created_at
		FROM attachments WHERE message_id = ? ORDER BY id`, messageID)
	if err != nil {
		return nil, fmt.Errorf("listing attachments: %w", err)
	}
	defer rows.Close()

	var attachments []Attachment
	for rows.Next() {
		var a Attachment
		var cid *string
		if err := rows.Scan(&a.ID, &a.MessageID, &a.Filename, &a.ContentType,
			&a.Size, &cid, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning attachment: %w", err)
		}
		if cid != nil {
			a.ContentID = *cid
		}
		attachments = append(attachments, a)
	}
	return attachments, rows.Err()
}

// GetAttachment returns a single attachment with its data.
func (db *DB) GetAttachment(id int64) (*Attachment, error) {
	a := &Attachment{}
	var cid *string
	err := db.conn.QueryRow(`
		SELECT id, message_id, filename, content_type, size, content_id, data, created_at
		FROM attachments WHERE id = ?`, id).Scan(
		&a.ID, &a.MessageID, &a.Filename, &a.ContentType,
		&a.Size, &cid, &a.Data, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting attachment: %w", err)
	}
	if cid != nil {
		a.ContentID = *cid
	}
	return a, nil
}

// GetAttachmentByContentID returns an inline attachment by Content-ID.
func (db *DB) GetAttachmentByContentID(messageID int64, contentID string) (*Attachment, error) {
	a := &Attachment{}
	var cid *string
	err := db.conn.QueryRow(`
		SELECT id, message_id, filename, content_type, size, content_id, data, created_at
		FROM attachments WHERE message_id = ? AND content_id = ?`, messageID, contentID).Scan(
		&a.ID, &a.MessageID, &a.Filename, &a.ContentType,
		&a.Size, &cid, &a.Data, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting attachment by content ID: %w", err)
	}
	if cid != nil {
		a.ContentID = *cid
	}
	return a, nil
}

// DeleteAttachments removes all attachments for a message.
func (db *DB) DeleteAttachments(messageID int64) error {
	_, err := db.conn.Exec("DELETE FROM attachments WHERE message_id = ?", messageID)
	return err
}
