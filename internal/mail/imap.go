package mail

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"github.com/user/mailo/internal/store"
)

// IMAPClient wraps IMAP operations for syncing mail.
type IMAPClient struct {
	pool    *Pool
	db      *store.DB
}

// NewIMAPClient creates a new IMAP sync client.
func NewIMAPClient(pool *Pool, db *store.DB) *IMAPClient {
	return &IMAPClient{pool: pool, db: db}
}

// SyncAccount synchronizes all folders for an account.
func (c *IMAPClient) SyncAccount(acct *store.Account, username, password string, maxDays int) error {
	client, err := c.pool.Get(acct.ID, acct.IMAPHost, acct.IMAPPort, username, password)
	if err != nil {
		return fmt.Errorf("connecting to IMAP: %w", err)
	}
	defer c.pool.Put(acct.ID, client)

	// List all mailboxes
	mailboxes, err := client.List("", "*", nil).Collect()
	if err != nil {
		return fmt.Errorf("listing mailboxes: %w", err)
	}

	for _, mbox := range mailboxes {
		folderType := detectFolderType(mbox)
		folder := &store.Folder{
			AccountID:  acct.ID,
			Name:       displayFolderName(mbox.Mailbox),
			RemoteName: mbox.Mailbox,
			FolderType: folderType,
		}

		folderID, err := c.db.UpsertFolder(folder)
		if err != nil {
			log.Printf("error upserting folder %s: %v", mbox.Mailbox, err)
			continue
		}

		if err := c.syncFolder(client, acct.ID, folderID, mbox.Mailbox, maxDays); err != nil {
			log.Printf("error syncing folder %s: %v", mbox.Mailbox, err)
		}
	}

	c.db.UpdateAccountSyncTime(acct.ID)
	return nil
}

// SyncFolder synchronizes a single folder.
func (c *IMAPClient) SyncFolder(acct *store.Account, folderID int64, remoteName, username, password string, maxDays int) error {
	client, err := c.pool.Get(acct.ID, acct.IMAPHost, acct.IMAPPort, username, password)
	if err != nil {
		return fmt.Errorf("connecting to IMAP: %w", err)
	}
	defer c.pool.Put(acct.ID, client)

	return c.syncFolder(client, acct.ID, folderID, remoteName, maxDays)
}

func (c *IMAPClient) syncFolder(client *imapclient.Client, accountID string, folderID int64, remoteName string, maxDays int) error {
	// Select the mailbox
	selData, err := client.Select(remoteName, nil).Wait()
	if err != nil {
		return fmt.Errorf("selecting mailbox %s: %w", remoteName, err)
	}

	// Update folder metadata
	c.db.UpsertFolder(&store.Folder{
		AccountID:    accountID,
		RemoteName:   remoteName,
		Name:         displayFolderName(remoteName),
		UIDValidity:  selData.UIDValidity,
		UIDNext:      uint32(selData.UIDNext),
		MessageCount: int(selData.NumMessages),
	})

	if selData.NumMessages == 0 {
		return nil
	}

	// Get the max UID we already have
	maxUID, err := c.db.GetMaxUID(folderID)
	if err != nil {
		return fmt.Errorf("getting max UID: %w", err)
	}

	// Build UID range for new messages
	var seqSet imap.UIDSet
	if maxUID > 0 {
		seqSet.AddRange(imap.UID(maxUID+1), imap.UID(0)) // maxUID+1:*
	} else {
		// First sync — only fetch messages from the last maxDays
		if maxDays > 0 {
			since := time.Now().AddDate(0, 0, -maxDays)
			// Use SEARCH to find messages since the cutoff date
			searchData, err := client.UIDSearch(&imap.SearchCriteria{
				Since: since,
			}, nil).Wait()
			if err != nil {
				// Fall back to fetching last 100 messages
				start := uint32(1)
				if selData.NumMessages > 100 {
					start = selData.NumMessages - 99
				}
				seqSet.AddRange(imap.UID(start), imap.UID(0))
			} else {
				for _, uid := range searchData.AllUIDs() {
					seqSet.AddNum(uid)
				}
			}
		} else {
			seqSet.AddRange(1, imap.UID(0))
		}
	}

	if len(seqSet) == 0 {
		return nil
	}

	// Fetch message envelopes and bodies
	fetchOptions := &imap.FetchOptions{
		UID:         true,
		Flags:       true,
		RFC822Size:  true,
		Envelope:    true,
		BodySection: []*imap.FetchItemBodySection{
			{Specifier: imap.PartSpecifierHeader},
			{Specifier: imap.PartSpecifierText},
		},
	}

	fetchCmd := client.Fetch(seqSet, fetchOptions)
	defer fetchCmd.Close()

	for {
		msgData := fetchCmd.Next()
		if msgData == nil {
			break
		}

		if err := c.processMessage(msgData, accountID, folderID); err != nil {
			log.Printf("error processing message: %v", err)
		}
	}

	if err := fetchCmd.Close(); err != nil {
		return fmt.Errorf("fetch command failed: %w", err)
	}

	// Update folder counts
	c.db.UpdateFolderCounts(folderID)
	return nil
}

// processMessage converts a fetched IMAP message to a stored message.
func (c *IMAPClient) processMessage(msgData *imapclient.FetchMessageData, accountID string, folderID int64) error {
	var uid imap.UID
	var flags []imap.Flag
	var size int64
	var headerData, bodyData []byte
	var envelope *imap.Envelope

	for {
		item := msgData.Next()
		if item == nil {
			break
		}

		switch data := item.(type) {
		case imapclient.FetchItemDataUID:
			uid = data.UID
		case imapclient.FetchItemDataFlags:
			flags = data.Flags
		case imapclient.FetchItemDataRFC822Size:
			size = data.Size
		case imapclient.FetchItemDataEnvelope:
			envelope = data.Envelope
		case imapclient.FetchItemDataBodySection:
			buf := new(bytes.Buffer)
			buf.ReadFrom(data.Literal)
			if data.Section != nil && data.Section.Specifier == imap.PartSpecifierHeader {
				headerData = buf.Bytes()
			} else {
				bodyData = buf.Bytes()
			}
		}
	}

	if uid == 0 || envelope == nil {
		return nil
	}

	// Parse the full message
	fullMsg := append(headerData, bodyData...)
	parsed, err := Parse(bytes.NewReader(fullMsg))
	if err != nil {
		parsed = &ParsedMessage{}
	}

	// Use envelope data where parsing may have failed
	if parsed.Subject == "" && envelope.Subject != "" {
		parsed.Subject = envelope.Subject
	}
	if parsed.FromAddress == "" && len(envelope.From) > 0 {
		parsed.FromName = envelope.From[0].Name
		parsed.FromAddress = envelope.From[0].Addr()
	}
	if parsed.MessageID == "" && envelope.MessageID != "" {
		parsed.MessageID = cleanMessageID(envelope.MessageID)
	}
	if parsed.InReplyTo == "" && len(envelope.InReplyTo) > 0 {
		parsed.InReplyTo = cleanMessageID(envelope.InReplyTo[0])
	}
	if parsed.Date.IsZero() && !envelope.Date.IsZero() {
		parsed.Date = envelope.Date
	}

	// Build address lists
	toJSON := addressListJSON(parsed.ToList)
	if toJSON == "" && len(envelope.To) > 0 {
		toJSON = envelopeAddressJSON(envelope.To)
	}
	ccJSON := addressListJSON(parsed.CcList)
	if ccJSON == "" && len(envelope.Cc) > 0 {
		ccJSON = envelopeAddressJSON(envelope.Cc)
	}
	bccJSON := addressListJSON(parsed.BccList)

	// Check flags
	seen, starred, answered, deleted, draft := false, false, false, false, false
	for _, f := range flags {
		switch f {
		case imap.FlagSeen:
			seen = true
		case imap.FlagFlagged:
			starred = true
		case imap.FlagAnswered:
			answered = true
		case imap.FlagDeleted:
			deleted = true
		case imap.FlagDraft:
			draft = true
		}
	}

	// Generate snippet
	snippet := Snippet(parsed.BodyText, 200)

	// Insert message
	msg := &store.Message{
		AccountID:      accountID,
		FolderID:       folderID,
		UID:            uint32(uid),
		MessageID:      parsed.MessageID,
		InReplyTo:      parsed.InReplyTo,
		Subject:        parsed.Subject,
		FromName:       parsed.FromName,
		FromAddress:    parsed.FromAddress,
		ToList:         toJSON,
		CcList:         ccJSON,
		BccList:        bccJSON,
		Date:           parsed.Date,
		Snippet:        snippet,
		BodyText:       parsed.BodyText,
		BodyHTML:        parsed.BodyHTML,
		HasAttachments: len(parsed.Attachments) > 0,
		Size:           int(size),
		Seen:           seen,
		Starred:        starred,
		Answered:       answered,
		Deleted:        deleted,
		Draft:          draft,
		RawHeader:      parsed.RawHeader,
	}

	msgID, err := c.db.InsertMessage(msg)
	if err != nil {
		return err
	}

	// Store attachments
	for _, att := range parsed.Attachments {
		c.db.InsertAttachment(&store.Attachment{
			MessageID:   msgID,
			Filename:    att.Filename,
			ContentType: att.ContentType,
			Size:        len(att.Data),
			ContentID:   att.ContentID,
			Data:        att.Data,
		})
	}

	return nil
}

// detectFolderType determines the type of an IMAP mailbox.
func detectFolderType(mbox *imap.ListData) string {
	// Check SPECIAL-USE attributes
	for _, attr := range mbox.Attrs {
		switch attr {
		case imap.MailboxAttrSent:
			return "sent"
		case imap.MailboxAttrDrafts:
			return "drafts"
		case imap.MailboxAttrTrash:
			return "trash"
		case imap.MailboxAttrJunk:
			return "spam"
		case imap.MailboxAttrArchive:
			return "archive"
		}
	}

	// Fall back to name-based detection
	name := strings.ToLower(mbox.Mailbox)
	switch {
	case name == "inbox":
		return "inbox"
	case strings.Contains(name, "sent"):
		return "sent"
	case strings.Contains(name, "draft"):
		return "drafts"
	case strings.Contains(name, "trash") || strings.Contains(name, "deleted"):
		return "trash"
	case strings.Contains(name, "spam") || strings.Contains(name, "junk"):
		return "spam"
	case strings.Contains(name, "archive"):
		return "archive"
	default:
		return "custom"
	}
}

// displayFolderName returns a human-readable folder name.
func displayFolderName(remoteName string) string {
	parts := strings.Split(remoteName, "/")
	name := parts[len(parts)-1]

	// Also try common delimiters
	parts = strings.Split(name, ".")
	name = parts[len(parts)-1]

	return name
}

// addressListJSON converts a list of addresses to JSON string.
func addressListJSON(addrs []Address) string {
	if len(addrs) == 0 {
		return "[]"
	}
	data, _ := json.Marshal(addrs)
	return string(data)
}

// envelopeAddressJSON converts IMAP envelope addresses to JSON.
func envelopeAddressJSON(addrs []imap.Address) string {
	list := make([]Address, 0, len(addrs))
	for _, a := range addrs {
		list = append(list, Address{
			Name:    a.Name,
			Address: a.Addr(),
		})
	}
	data, _ := json.Marshal(list)
	return string(data)
}

// DeleteMessages marks messages for deletion on the IMAP server.
func (c *IMAPClient) DeleteMessages(acct *store.Account, folderName string, uids []uint32, username, password string) error {
	client, err := c.pool.Get(acct.ID, acct.IMAPHost, acct.IMAPPort, username, password)
	if err != nil {
		return fmt.Errorf("connecting to IMAP: %w", err)
	}
	defer c.pool.Put(acct.ID, client)

	if _, err := client.Select(folderName, nil).Wait(); err != nil {
		return fmt.Errorf("selecting mailbox: %w", err)
	}

	var uidSet imap.UIDSet
	for _, uid := range uids {
		uidSet.AddNum(imap.UID(uid))
	}

	// Add \Deleted flag
	storeFlags := imap.StoreFlags{
		Op:    imap.StoreFlagsAdd,
		Flags: []imap.Flag{imap.FlagDeleted},
	}
	if err := client.Store(uidSet, &storeFlags, nil).Close(); err != nil {
		return fmt.Errorf("flagging deleted: %w", err)
	}

	// Expunge
	if err := client.Expunge().Close(); err != nil {
		return fmt.Errorf("expunging: %w", err)
	}

	return nil
}

// MoveMessages moves messages to a different folder via IMAP.
func (c *IMAPClient) MoveMessages(acct *store.Account, fromFolder, toFolder string, uids []uint32, username, password string) error {
	client, err := c.pool.Get(acct.ID, acct.IMAPHost, acct.IMAPPort, username, password)
	if err != nil {
		return fmt.Errorf("connecting to IMAP: %w", err)
	}
	defer c.pool.Put(acct.ID, client)

	if _, err := client.Select(fromFolder, nil).Wait(); err != nil {
		return fmt.Errorf("selecting mailbox: %w", err)
	}

	var uidSet imap.UIDSet
	for _, uid := range uids {
		uidSet.AddNum(imap.UID(uid))
	}

	// Copy to destination
	if _, err := client.Copy(uidSet, toFolder).Wait(); err != nil {
		return fmt.Errorf("copying messages: %w", err)
	}

	// Delete from source
	storeFlags := imap.StoreFlags{
		Op:    imap.StoreFlagsAdd,
		Flags: []imap.Flag{imap.FlagDeleted},
	}
	if err := client.Store(uidSet, &storeFlags, nil).Close(); err != nil {
		return fmt.Errorf("flagging deleted: %w", err)
	}

	return client.Expunge().Close()
}

// UpdateFlags sets flags on a message via IMAP.
func (c *IMAPClient) UpdateFlags(acct *store.Account, folderName string, uid uint32, flags []imap.Flag, add bool, username, password string) error {
	client, err := c.pool.Get(acct.ID, acct.IMAPHost, acct.IMAPPort, username, password)
	if err != nil {
		return fmt.Errorf("connecting to IMAP: %w", err)
	}
	defer c.pool.Put(acct.ID, client)

	if _, err := client.Select(folderName, nil).Wait(); err != nil {
		return fmt.Errorf("selecting mailbox: %w", err)
	}

	var uidSet imap.UIDSet
	uidSet.AddNum(imap.UID(uid))

	op := imap.StoreFlagsAdd
	if !add {
		op = imap.StoreFlagsDel
	}

	storeFlags := imap.StoreFlags{
		Op:    op,
		Flags: flags,
	}

	return client.Store(uidSet, &storeFlags, nil).Close()
}
