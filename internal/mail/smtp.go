package mail

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"path/filepath"
	"strings"
	"time"

	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
)

// SMTPClient handles sending emails via SMTP.
type SMTPClient struct{}

// NewSMTPClient creates a new SMTP client.
func NewSMTPClient() *SMTPClient {
	return &SMTPClient{}
}

// OutgoingMessage holds the data needed to compose and send an email.
type OutgoingMessage struct {
	From        Address
	To          []Address
	Cc          []Address
	Bcc         []Address
	Subject     string
	BodyText    string
	BodyHTML    string
	InReplyTo   string
	References  string
	Attachments []OutgoingAttachment
}

// OutgoingAttachment holds attachment data for outgoing mail.
type OutgoingAttachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

// Send composes and sends an email via SMTP.
func (c *SMTPClient) Send(host string, port int, username, password string, msg *OutgoingMessage) error {
	// Build the RFC 5322 message
	var buf bytes.Buffer
	boundary := fmt.Sprintf("mailo-%d", time.Now().UnixNano())

	// Headers
	buf.WriteString(fmt.Sprintf("From: %s\r\n", formatAddress(msg.From)))
	buf.WriteString(fmt.Sprintf("To: %s\r\n", formatAddressList(msg.To)))
	if len(msg.Cc) > 0 {
		buf.WriteString(fmt.Sprintf("Cc: %s\r\n", formatAddressList(msg.Cc)))
	}
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", encodeSubject(msg.Subject)))
	buf.WriteString(fmt.Sprintf("Date: %s\r\n", time.Now().Format(time.RFC1123Z)))
	buf.WriteString(fmt.Sprintf("Message-Id: <%d@mailo>\r\n", time.Now().UnixNano()))
	buf.WriteString("MIME-Version: 1.0\r\n")

	if msg.InReplyTo != "" {
		buf.WriteString(fmt.Sprintf("In-Reply-To: <%s>\r\n", msg.InReplyTo))
	}
	if msg.References != "" {
		buf.WriteString(fmt.Sprintf("References: %s\r\n", msg.References))
	}

	hasAttachments := len(msg.Attachments) > 0
	hasHTML := msg.BodyHTML != ""
	hasText := msg.BodyText != ""
	hasBothBodies := hasText && hasHTML

	if hasAttachments {
		// Mixed with attachments
		buf.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=\"%s\"\r\n", boundary))
		buf.WriteString("\r\n")

		if hasBothBodies {
			// Nested alternative inside mixed
			altBoundary := boundary + "-alt"
			buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", altBoundary))
			writeTextPart(&buf, altBoundary, msg.BodyText)
			writeHTMLPart(&buf, altBoundary, msg.BodyHTML)
			buf.WriteString(fmt.Sprintf("--%s--\r\n", altBoundary))
		} else if hasHTML {
			buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			buf.WriteString("Content-Type: text/html; charset=utf-8\r\n")
			buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
			writeQP(&buf, msg.BodyHTML)
			buf.WriteString("\r\n")
		} else {
			buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
			buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
			writeQP(&buf, msg.BodyText)
			buf.WriteString("\r\n")
		}

		// Attachments
		for _, att := range msg.Attachments {
			writeAttachment(&buf, boundary, &att)
		}
		buf.WriteString(fmt.Sprintf("--%s--\r\n", boundary))

	} else if hasBothBodies {
		// Alternative (text + HTML, no attachments)
		buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n", boundary))
		buf.WriteString("\r\n")
		writeTextPart(&buf, boundary, msg.BodyText)
		writeHTMLPart(&buf, boundary, msg.BodyHTML)
		buf.WriteString(fmt.Sprintf("--%s--\r\n", boundary))

	} else if hasHTML {
		buf.WriteString("Content-Type: text/html; charset=utf-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
		writeQP(&buf, msg.BodyHTML)

	} else {
		buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
		writeQP(&buf, msg.BodyText)
	}

	// Collect all recipients
	var recipients []string
	for _, addr := range msg.To {
		recipients = append(recipients, addr.Address)
	}
	for _, addr := range msg.Cc {
		recipients = append(recipients, addr.Address)
	}
	for _, addr := range msg.Bcc {
		recipients = append(recipients, addr.Address)
	}

	// Connect and send
	return c.sendRaw(host, port, username, password, msg.From.Address, recipients, buf.Bytes())
}

func (c *SMTPClient) sendRaw(host string, port int, username, password, from string, to []string, msgData []byte) error {
	addr := fmt.Sprintf("%s:%d", host, port)

	var conn *smtp.Client
	var err error

	if port == 465 {
		// Implicit TLS (SMTPS)
		tlsConn, tlsErr := tls.DialWithDialer(
			&net.Dialer{Timeout: 30 * time.Second},
			"tcp", addr,
			&tls.Config{ServerName: host},
		)
		if tlsErr != nil {
			return fmt.Errorf("TLS connect: %w", tlsErr)
		}
		conn = smtp.NewClient(tlsConn)
	} else {
		// STARTTLS (port 587 or 25)
		tlsConfig := &tls.Config{ServerName: host}
		conn, err = smtp.DialStartTLS(addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("connecting with STARTTLS: %w", err)
		}
	}
	defer conn.Close()

	// Authenticate
	auth := sasl.NewPlainClient("", username, password)
	if err := conn.Auth(auth); err != nil {
		return fmt.Errorf("authentication: %w", err)
	}

	// Send
	if err := conn.Mail(from, nil); err != nil {
		return fmt.Errorf("MAIL FROM: %w", err)
	}

	for _, rcpt := range to {
		if err := conn.Rcpt(rcpt, nil); err != nil {
			return fmt.Errorf("RCPT TO %s: %w", rcpt, err)
		}
	}

	w, err := conn.Data()
	if err != nil {
		return fmt.Errorf("DATA: %w", err)
	}

	if _, err := w.Write(msgData); err != nil {
		return fmt.Errorf("writing message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("closing data: %w", err)
	}

	return conn.Quit()
}

// Helper functions for MIME composition

func writeTextPart(buf *bytes.Buffer, boundary, text string) {
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	writeQP(buf, text)
	buf.WriteString("\r\n")
}

func writeHTMLPart(buf *bytes.Buffer, boundary, html string) {
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString("Content-Type: text/html; charset=utf-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	writeQP(buf, html)
	buf.WriteString("\r\n")
}

func writeAttachment(buf *bytes.Buffer, boundary string, att *OutgoingAttachment) {
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))

	contentType := att.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	encodedName := mime.QEncoding.Encode("utf-8", att.Filename)
	buf.WriteString(fmt.Sprintf("Content-Type: %s; name=\"%s\"\r\n", contentType, encodedName))
	buf.WriteString("Content-Transfer-Encoding: base64\r\n")
	buf.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n\r\n",
		mime.QEncoding.Encode("utf-8", att.Filename)))

	// Write base64 encoded data in 76-char lines
	encoded := base64.StdEncoding.EncodeToString(att.Data)
	for i := 0; i < len(encoded); i += 76 {
		end := i + 76
		if end > len(encoded) {
			end = len(encoded)
		}
		buf.WriteString(encoded[i:end])
		buf.WriteString("\r\n")
	}
}

func writeQP(buf *bytes.Buffer, text string) {
	w := quotedprintable.NewWriter(buf)
	io.WriteString(w, text)
	w.Close()
}

func formatAddress(a Address) string {
	if a.Name != "" {
		return fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", a.Name), a.Address)
	}
	return a.Address
}

func formatAddressList(addrs []Address) string {
	parts := make([]string, 0, len(addrs))
	for _, a := range addrs {
		parts = append(parts, formatAddress(a))
	}
	return strings.Join(parts, ", ")
}

func encodeSubject(subject string) string {
	needsEncoding := false
	for _, r := range subject {
		if r > 127 {
			needsEncoding = true
			break
		}
	}
	if !needsEncoding {
		return subject
	}
	return mime.QEncoding.Encode("utf-8", subject)
}

// DetectContentType returns a MIME type based on file extension.
func DetectContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	types := map[string]string{
		".pdf":  "application/pdf",
		".doc":  "application/msword",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xls":  "application/vnd.ms-excel",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".ppt":  "application/vnd.ms-powerpoint",
		".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
		".zip":  "application/zip",
		".gz":   "application/gzip",
		".tar":  "application/x-tar",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
		".svg":  "image/svg+xml",
		".webp": "image/webp",
		".mp3":  "audio/mpeg",
		".mp4":  "video/mp4",
		".txt":  "text/plain",
		".html": "text/html",
		".css":  "text/css",
		".js":   "application/javascript",
		".json": "application/json",
		".xml":  "application/xml",
		".csv":  "text/csv",
	}
	if ct, ok := types[ext]; ok {
		return ct
	}
	return "application/octet-stream"
}
