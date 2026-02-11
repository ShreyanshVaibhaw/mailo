package mail

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"mailo/internal/store"
)

// SyncResult holds the outcome of a sync operation.
type SyncResult struct {
	NewMessages int      `json:"new_messages"`
	Folders     []string `json:"folders"`
	Errors      []string `json:"errors,omitempty"`
}

// ConnectIMAP establishes an authenticated IMAP connection.
func ConnectIMAP(host string, port int, username, password string) (*imapclient.Client, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	opts := &imapclient.Options{
		TLSConfig: &tls.Config{ServerName: host},
	}

	var client *imapclient.Client
	var err error

	if port == 993 {
		client, err = imapclient.DialTLS(addr, opts)
	} else {
		client, err = imapclient.DialStartTLS(addr, opts)
	}
	if err != nil {
		return nil, fmt.Errorf("connecting to %s: %w", addr, err)
	}

	if err := client.Login(username, password).Wait(); err != nil {
		client.Close()
		return nil, fmt.Errorf("login failed: %w", err)
	}

	return client, nil
}

// SyncAccount syncs all folders for the given account.
func SyncAccount(client *imapclient.Client, accountID string, db *store.DB, dataDir string) (*SyncResult, error) {
	result := &SyncResult{}

	listCmd := client.List("", "*", nil)
	var mailboxes []string
	for {
		data := listCmd.Next()
		if data == nil {
			break
		}
		mailboxes = append(mailboxes, data.Mailbox)
	}
	if err := listCmd.Close(); err != nil {
		return nil, fmt.Errorf("listing mailboxes: %w", err)
	}

	result.Folders = mailboxes

	for _, mbox := range mailboxes {
		count, err := syncFolder(client, accountID, mbox, db, dataDir)
		if err != nil {
			log.Printf("Error syncing %s/%s: %v", accountID[:8], mbox, err)
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", mbox, err))
			continue
		}
		result.NewMessages += count
	}

	return result, nil
}

func syncFolder(client *imapclient.Client, accountID, folder string, db *store.DB, dataDir string) (int, error) {
	selectData, err := client.Select(folder, nil).Wait()
	if err != nil {
		return 0, fmt.Errorf("selecting %s: %w", folder, err)
	}

	if selectData.NumMessages == 0 {
		return 0, nil
	}

	maxUID, err := db.GetMaxUID(accountID, folder)
	if err != nil {
		return 0, fmt.Errorf("getting max UID: %w", err)
	}

	// Skip if already up to date
	if selectData.UIDNext > 0 && imap.UID(maxUID) >= selectData.UIDNext-1 {
		return 0, nil
	}

	startUID := imap.UID(maxUID + 1)
	var uidSet imap.UIDSet
	uidSet.AddRange(startUID, 0) // 0 = * (highest available UID)

	bodySection := imap.FetchItemBodySection{Peek: true}
	fetchOpts := &imap.FetchOptions{
		Envelope:    true,
		Flags:       true,
		UID:         true,
		RFC822Size:  true,
		BodySection: []*imap.FetchItemBodySection{&bodySection},
	}

	fetchCmd := client.Fetch(uidSet, fetchOpts)
	count := 0

	for {
		msgData := fetchCmd.Next()
		if msgData == nil {
			break
		}

		buf, err := msgData.Collect()
		if err != nil {
			log.Printf("Error collecting message: %v", err)
			continue
		}

		rawBody := buf.FindBodySection(&bodySection)
		if rawBody == nil {
			log.Printf("No body for UID %d in %s", buf.UID, folder)
			continue
		}

		parsed, err := Parse(bytes.NewReader(rawBody))
		if err != nil {
			log.Printf("Parse error UID %d: %v", buf.UID, err)
			continue
		}

		// Fill in missing fields from IMAP envelope
		if buf.Envelope != nil {
			if parsed.Subject == "" {
				parsed.Subject = buf.Envelope.Subject
			}
			if parsed.FromAddress == "" && len(buf.Envelope.From) > 0 {
				parsed.FromName = buf.Envelope.From[0].Name
				parsed.FromAddress = buf.Envelope.From[0].Addr()
			}
			if parsed.Date.IsZero() {
				parsed.Date = buf.Envelope.Date
			}
			if parsed.MessageID == "" {
				parsed.MessageID = buf.Envelope.MessageID
			}
			if parsed.InReplyTo == "" && len(buf.Envelope.InReplyTo) > 0 {
				parsed.InReplyTo = buf.Envelope.InReplyTo[0]
			}
		}

		// Map IMAP flags
		isRead := false
		isStarred := false
		for _, f := range buf.Flags {
			switch f {
			case imap.FlagSeen:
				isRead = true
			case imap.FlagFlagged:
				isStarred = true
			}
		}

		toJSON, _ := json.Marshal(parsed.ToList)
		ccJSON, _ := json.Marshal(parsed.CcList)
		bccJSON, _ := json.Marshal(parsed.BccList)
		if toJSON == nil {
			toJSON = []byte("[]")
		}
		if ccJSON == nil {
			ccJSON = []byte("[]")
		}
		if bccJSON == nil {
			bccJSON = []byte("[]")
		}

		snippet := Snippet(parsed.BodyText, 200)

		msg := &store.Message{
			AccountID:      accountID,
			Folder:         folder,
			UID:            uint32(buf.UID),
			MessageID:      parsed.MessageID,
			InReplyTo:      parsed.InReplyTo,
			Subject:        parsed.Subject,
			FromName:       parsed.FromName,
			FromAddress:    parsed.FromAddress,
			ToList:         string(toJSON),
			CcList:         string(ccJSON),
			BccList:        string(bccJSON),
			Date:           parsed.Date,
			Snippet:        snippet,
			BodyText:       parsed.BodyText,
			BodyHTML:        parsed.BodyHTML,
			HasAttachments: len(parsed.Attachments) > 0,
			Size:           int(buf.RFC822Size),
			IsRead:         isRead,
			IsStarred:      isStarred,
		}

		msgID, err := db.InsertMessage(msg)
		if err != nil {
			log.Printf("Error inserting UID %d: %v", buf.UID, err)
			continue
		}
		if msgID == 0 {
			continue // duplicate, INSERT OR IGNORE
		}

		// Save attachments to disk (encrypted if available)
		for _, att := range parsed.Attachments {
			a := &store.Attachment{
				MessageID:   msgID,
				Filename:    att.Filename,
				ContentType: att.ContentType,
				Size:        len(att.Data),
				ContentID:   att.ContentID,
			}

			attID, err := db.InsertAttachment(a)
			if err != nil {
				log.Printf("Error inserting attachment: %v", err)
				continue
			}

			data := att.Data
			if db.Encrypt != nil {
				enc, err := db.Encrypt(data)
				if err != nil {
					log.Printf("Error encrypting attachment %d: %v", attID, err)
				} else {
					data = enc
				}
			}

			attDir := filepath.Join(dataDir, "attachments")
			os.MkdirAll(attDir, 0700)
			attPath := filepath.Join(attDir, fmt.Sprintf("%d", attID))
			if err := os.WriteFile(attPath, data, 0600); err != nil {
				log.Printf("Error saving attachment %d to disk: %v", attID, err)
			}
		}

		count++
	}

	if err := fetchCmd.Close(); err != nil {
		return count, fmt.Errorf("fetch close: %w", err)
	}

	return count, nil
}

// ValidateIMAP tests that IMAP credentials are valid by connecting and logging in.
func ValidateIMAP(host string, port int, username, password string) error {
	client, err := ConnectIMAP(host, port, username, password)
	if err != nil {
		return err
	}
	client.Logout().Wait()
	client.Close()
	return nil
}
