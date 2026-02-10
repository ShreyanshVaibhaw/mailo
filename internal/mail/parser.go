package mail

import (
	"fmt"
	"io"
	"strings"
	"time"

	gomail "github.com/emersion/go-message/mail"
)

// ParsedMessage holds extracted data from a raw MIME message.
type ParsedMessage struct {
	MessageID   string
	InReplyTo   string
	Subject     string
	FromName    string
	FromAddress string
	ToList      []Address
	CcList      []Address
	BccList     []Address
	Date        time.Time
	BodyText    string
	BodyHTML    string
	Attachments []ParsedAttachment
}

// Address represents an email address with optional display name.
type Address struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

// ParsedAttachment holds data extracted from a MIME attachment.
type ParsedAttachment struct {
	Filename    string
	ContentType string
	ContentID   string
	Data        []byte
	Inline      bool
}

// Parse reads a raw MIME message and extracts headers, body parts, and attachments.
func Parse(r io.Reader) (*ParsedMessage, error) {
	mr, err := gomail.CreateReader(r)
	if err != nil {
		return nil, fmt.Errorf("creating mail reader: %w", err)
	}

	msg := &ParsedMessage{}

	h := mr.Header
	msg.Subject, _ = h.Subject()
	msg.Date, _ = h.Date()
	if msg.Date.IsZero() {
		msg.Date = time.Now()
	}

	msgID, _ := h.MessageID()
	msg.MessageID = msgID

	inReplyTo, _ := h.MsgIDList("In-Reply-To")
	if len(inReplyTo) > 0 {
		msg.InReplyTo = inReplyTo[0]
	}

	if from, err := h.AddressList("From"); err == nil && len(from) > 0 {
		msg.FromName = from[0].Name
		msg.FromAddress = from[0].Address
	}
	if to, err := h.AddressList("To"); err == nil {
		for _, a := range to {
			msg.ToList = append(msg.ToList, Address{Name: a.Name, Address: a.Address})
		}
	}
	if cc, err := h.AddressList("Cc"); err == nil {
		for _, a := range cc {
			msg.CcList = append(msg.CcList, Address{Name: a.Name, Address: a.Address})
		}
	}
	if bcc, err := h.AddressList("Bcc"); err == nil {
		for _, a := range bcc {
			msg.BccList = append(msg.BccList, Address{Name: a.Name, Address: a.Address})
		}
	}

	// Iterate body parts
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}

		switch h := p.Header.(type) {
		case *gomail.InlineHeader:
			ct, _, _ := h.ContentType()
			body, err := io.ReadAll(p.Body)
			if err != nil {
				continue
			}

			contentID := h.Get("Content-Id")
			if contentID != "" && !strings.HasPrefix(ct, "text/") {
				// Inline image (referenced via Content-ID in HTML)
				msg.Attachments = append(msg.Attachments, ParsedAttachment{
					ContentType: ct,
					ContentID:   strings.Trim(contentID, "<>"),
					Data:        body,
					Inline:      true,
				})
			} else if strings.HasPrefix(ct, "text/plain") && msg.BodyText == "" {
				msg.BodyText = string(body)
			} else if strings.HasPrefix(ct, "text/html") && msg.BodyHTML == "" {
				msg.BodyHTML = string(body)
			}

		case *gomail.AttachmentHeader:
			filename, _ := h.Filename()
			ct, _, _ := h.ContentType()
			data, err := io.ReadAll(p.Body)
			if err != nil {
				continue
			}
			msg.Attachments = append(msg.Attachments, ParsedAttachment{
				Filename:    filename,
				ContentType: ct,
				Data:        data,
			})
		}
	}

	return msg, nil
}

// Snippet returns a truncated plain-text snippet suitable for preview.
func Snippet(text string, maxLen int) string {
	text = strings.TrimSpace(text)
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > maxLen {
		return text[:maxLen]
	}
	return text
}
