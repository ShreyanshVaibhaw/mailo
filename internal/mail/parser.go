package mail

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"strings"
	"time"

	"github.com/emersion/go-message"
	_ "github.com/emersion/go-message/charset"
	"github.com/emersion/go-message/mail"
)

// ParsedMessage holds the extracted parts of an email.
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
	RawHeader   string
}

// Address represents an email address with optional display name.
type Address struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

// ParsedAttachment holds attachment data from parsing.
type ParsedAttachment struct {
	Filename    string
	ContentType string
	ContentID   string
	Data        []byte
	Inline      bool
}

// Parse reads a raw email message and extracts its parts.
func Parse(r io.Reader) (*ParsedMessage, error) {
	entity, err := message.Read(r)
	if err != nil && !message.IsUnknownCharset(err) {
		return nil, fmt.Errorf("reading message: %w", err)
	}

	msg := &ParsedMessage{
		Date: time.Now(),
	}

	// Extract headers
	header := entity.Header
	msg.Subject, _ = new(mail.Header).Subject()

	// Parse using mail-specific reader
	mailReader, err := mail.CreateReader(io.MultiReader(
		bytes.NewReader(headerToBytes(header)),
		entity.Body,
	))
	if err != nil {
		// Fallback: try to extract what we can from headers
		msg.Subject = header.Get("Subject")
		msg.MessageID = cleanMessageID(header.Get("Message-Id"))
		msg.InReplyTo = cleanMessageID(header.Get("In-Reply-To"))
		msg.RawHeader = headerString(header)
		return msg, nil
	}
	defer mailReader.Close()

	// Extract mail headers
	mailHeader := mailReader.Header
	msg.Subject, _ = mailHeader.Subject()
	msg.Date, _ = mailHeader.Date()
	msg.MessageID = cleanMessageID(mailHeader.Get("Message-Id"))
	msg.InReplyTo = cleanMessageID(mailHeader.Get("In-Reply-To"))
	msg.RawHeader = headerString(header)

	// From
	fromAddrs, _ := mailHeader.AddressList("From")
	if len(fromAddrs) > 0 {
		msg.FromName = fromAddrs[0].Name
		msg.FromAddress = fromAddrs[0].Address
	}

	// To
	toAddrs, _ := mailHeader.AddressList("To")
	for _, a := range toAddrs {
		msg.ToList = append(msg.ToList, Address{Name: a.Name, Address: a.Address})
	}

	// CC
	ccAddrs, _ := mailHeader.AddressList("Cc")
	for _, a := range ccAddrs {
		msg.CcList = append(msg.CcList, Address{Name: a.Name, Address: a.Address})
	}

	// BCC
	bccAddrs, _ := mailHeader.AddressList("Bcc")
	for _, a := range bccAddrs {
		msg.BccList = append(msg.BccList, Address{Name: a.Name, Address: a.Address})
	}

	// Process MIME parts
	for {
		part, err := mailReader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}

		switch h := part.Header.(type) {
		case *mail.InlineHeader:
			contentType, _, _ := h.ContentType()
			body, _ := io.ReadAll(part.Body)

			if strings.HasPrefix(contentType, "text/plain") && msg.BodyText == "" {
				msg.BodyText = string(body)
			} else if strings.HasPrefix(contentType, "text/html") && msg.BodyHTML == "" {
				msg.BodyHTML = string(body)
			} else if contentID := h.Get("Content-Id"); contentID != "" {
				// Inline attachment (embedded image, etc.)
				msg.Attachments = append(msg.Attachments, ParsedAttachment{
					Filename:    filenameFromHeader(h.Header),
					ContentType: contentType,
					ContentID:   cleanMessageID(contentID),
					Data:        body,
					Inline:      true,
				})
			}

		case *mail.AttachmentHeader:
			filename, _ := h.Filename()
			contentType, _, _ := h.ContentType()
			data, _ := io.ReadAll(part.Body)

			msg.Attachments = append(msg.Attachments, ParsedAttachment{
				Filename:    filename,
				ContentType: contentType,
				Data:        data,
				Inline:      false,
			})
		}
	}

	return msg, nil
}

// Snippet generates a short preview of the message body.
func Snippet(text string, maxLen int) string {
	// Clean up whitespace
	text = strings.Join(strings.Fields(text), " ")
	text = strings.TrimSpace(text)

	if len(text) > maxLen {
		// Cut at word boundary
		cut := strings.LastIndex(text[:maxLen], " ")
		if cut > maxLen/2 {
			text = text[:cut] + "..."
		} else {
			text = text[:maxLen] + "..."
		}
	}
	return text
}

// cleanMessageID strips angle brackets from message IDs.
func cleanMessageID(id string) string {
	id = strings.TrimSpace(id)
	id = strings.TrimPrefix(id, "<")
	id = strings.TrimSuffix(id, ">")
	return id
}

// headerToBytes serializes a message header to bytes.
func headerToBytes(h message.Header) []byte {
	var buf bytes.Buffer
	fields := h.Fields()
	for fields.Next() {
		buf.WriteString(fields.Key())
		buf.WriteString(": ")
		buf.WriteString(fields.Value())
		buf.WriteString("\r\n")
	}
	buf.WriteString("\r\n")
	return buf.Bytes()
}

// headerString returns a string representation of the header.
func headerString(h message.Header) string {
	return string(headerToBytes(h))
}

// filenameFromHeader extracts a filename from Content-Disposition or Content-Type.
func filenameFromHeader(h message.Header) string {
	_, params, _ := mime.ParseMediaType(h.Get("Content-Disposition"))
	if name, ok := params["filename"]; ok {
		return name
	}
	_, params, _ = mime.ParseMediaType(h.Get("Content-Type"))
	if name, ok := params["name"]; ok {
		return name
	}
	return "attachment"
}
