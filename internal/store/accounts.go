package store

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Account represents an email account configuration.
type Account struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	IMAPHost       string    `json:"imap_host"`
	IMAPPort       int       `json:"imap_port"`
	SMTPHost       string    `json:"smtp_host"`
	SMTPPort       int       `json:"smtp_port"`
	CredentialData string    `json:"credential_data,omitempty"` // base64 encoded encrypted blob
	Color          string    `json:"color"`
	SortOrder      int       `json:"sort_order"`
	Enabled        bool      `json:"enabled"`
	LastSyncAt     *string   `json:"last_sync_at,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CreateAccount inserts a new email account.
func (db *DB) CreateAccount(acct *Account) error {
	if acct.ID == "" {
		acct.ID = uuid.New().String()
	}

	_, err := db.conn.Exec(`
		INSERT INTO accounts (id, name, email, imap_host, imap_port, smtp_host, smtp_port, credential_data, color, sort_order, enabled)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		acct.ID, acct.Name, acct.Email,
		acct.IMAPHost, acct.IMAPPort,
		acct.SMTPHost, acct.SMTPPort,
		decodeCredentialData(acct.CredentialData),
		acct.Color, acct.SortOrder, acct.Enabled,
	)
	if err != nil {
		return fmt.Errorf("creating account: %w", err)
	}
	return nil
}

func decodeCredentialData(encoded string) []byte {
	data, _ := base64.StdEncoding.DecodeString(encoded)
	return data
}

// GetAccount returns a single account by ID.
func (db *DB) GetAccount(id string) (*Account, error) {
	acct := &Account{}
	var credData []byte
	var lastSync sql.NullString

	err := db.conn.QueryRow(`
		SELECT id, name, email, imap_host, imap_port, smtp_host, smtp_port,
			   credential_data, color, sort_order, enabled, last_sync_at, created_at, updated_at
		FROM accounts WHERE id = ?`, id).Scan(
		&acct.ID, &acct.Name, &acct.Email,
		&acct.IMAPHost, &acct.IMAPPort,
		&acct.SMTPHost, &acct.SMTPPort,
		&credData, &acct.Color, &acct.SortOrder,
		&acct.Enabled, &lastSync,
		&acct.CreatedAt, &acct.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("account not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("getting account: %w", err)
	}

	acct.CredentialData = base64.StdEncoding.EncodeToString(credData)
	if lastSync.Valid {
		acct.LastSyncAt = &lastSync.String
	}
	return acct, nil
}

// ListAccounts returns all accounts ordered by sort_order.
func (db *DB) ListAccounts() ([]Account, error) {
	rows, err := db.conn.Query(`
		SELECT id, name, email, imap_host, imap_port, smtp_host, smtp_port,
			   credential_data, color, sort_order, enabled, last_sync_at, created_at, updated_at
		FROM accounts ORDER BY sort_order, name`)
	if err != nil {
		return nil, fmt.Errorf("listing accounts: %w", err)
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var acct Account
		var credData []byte
		var lastSync sql.NullString

		if err := rows.Scan(
			&acct.ID, &acct.Name, &acct.Email,
			&acct.IMAPHost, &acct.IMAPPort,
			&acct.SMTPHost, &acct.SMTPPort,
			&credData, &acct.Color, &acct.SortOrder,
			&acct.Enabled, &lastSync,
			&acct.CreatedAt, &acct.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning account: %w", err)
		}

		acct.CredentialData = base64.StdEncoding.EncodeToString(credData)
		if lastSync.Valid {
			acct.LastSyncAt = &lastSync.String
		}
		accounts = append(accounts, acct)
	}
	return accounts, rows.Err()
}

// UpdateAccount updates an existing account.
func (db *DB) UpdateAccount(acct *Account) error {
	_, err := db.conn.Exec(`
		UPDATE accounts SET name=?, email=?, imap_host=?, imap_port=?, smtp_host=?, smtp_port=?,
			   credential_data=?, color=?, sort_order=?, enabled=?, updated_at=CURRENT_TIMESTAMP
		WHERE id=?`,
		acct.Name, acct.Email,
		acct.IMAPHost, acct.IMAPPort,
		acct.SMTPHost, acct.SMTPPort,
		decodeCredentialData(acct.CredentialData),
		acct.Color, acct.SortOrder, acct.Enabled,
		acct.ID,
	)
	if err != nil {
		return fmt.Errorf("updating account: %w", err)
	}
	return nil
}

// DeleteAccount removes an account and all its data.
func (db *DB) DeleteAccount(id string) error {
	_, err := db.conn.Exec("DELETE FROM accounts WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting account: %w", err)
	}
	return nil
}

// UpdateAccountSyncTime updates the last sync timestamp.
func (db *DB) UpdateAccountSyncTime(id string) error {
	_, err := db.conn.Exec("UPDATE accounts SET last_sync_at = CURRENT_TIMESTAMP WHERE id = ?", id)
	return err
}
