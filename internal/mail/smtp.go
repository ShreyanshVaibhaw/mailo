package mail

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/smtp"
	"strconv"
	"time"

	gomail "github.com/emersion/go-message/mail"
)

// OutgoingMessage holds all data needed to send an email.
type OutgoingMessage struct {
	From        string               `json:"from"`
	To          []string             `json:"to"`
	Cc          []string             `json:"cc,omitempty"`
	Bcc         []string             `json:"bcc,omitempty"`
	Subject     string               `json:"subject"`
	BodyText    string               `json:"body_text"`
	BodyHTML    string               `json:"body_html,omitempty"`
	InReplyTo   string               `json:"in_reply_to,omitempty"`
	Attachments []OutgoingAttachment `json:"attachments,omitempty"`
}

// OutgoingAttachment holds file data for an outgoing email attachment.
type OutgoingAttachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Data        []byte `json:"data"`
}

// SendSMTP composes a MIME message and sends it via SMTP.
func SendSMTP(host string, port int, username, password string, msg *OutgoingMessage) error {
	var recipients []string
	recipients = append(recipients, msg.To...)
	recipients = append(recipients, msg.Cc...)
	recipients = append(recipients, msg.Bcc...)

	var buf bytes.Buffer
	if err := composeMIME(&buf, msg); err != nil {
		return fmt.Errorf("composing message: %w", err)
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))

	if port == 465 {
		return sendTLS(host, addr, username, password, msg.From, recipients, buf.Bytes())
	}

	// Port 587: STARTTLS (handled automatically by smtp.SendMail)
	auth := smtp.PlainAuth("", username, password, host)
	return smtp.SendMail(addr, auth, msg.From, recipients, buf.Bytes())
}

func sendTLS(host, addr, username, password, from string, to []string, message []byte) error {
	conn, err := tls.DialWithDialer(
		&net.Dialer{Timeout: 30 * time.Second},
		"tcp", addr,
		&tls.Config{ServerName: host},
	)
	if err != nil {
		return fmt.Errorf("TLS connect: %w", err)
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("SMTP client: %w", err)
	}
	defer client.Close()

	auth := smtp.PlainAuth("", username, password, host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("auth: %w", err)
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("MAIL FROM: %w", err)
	}
	for _, r := range to {
		if err := client.Rcpt(r); err != nil {
			return fmt.Errorf("RCPT TO %s: %w", r, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("DATA: %w", err)
	}
	if _, err := w.Write(message); err != nil {
		return fmt.Errorf("writing message: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("closing data: %w", err)
	}

	return client.Quit()
}

func composeMIME(w io.Writer, msg *OutgoingMessage) error {
	var h gomail.Header
	h.SetDate(time.Now())
	h.SetSubject(msg.Subject)
	h.SetAddressList("From", []*gomail.Address{{Address: msg.From}})

	var toAddrs []*gomail.Address
	for _, t := range msg.To {
		toAddrs = append(toAddrs, &gomail.Address{Address: t})
	}
	h.SetAddressList("To", toAddrs)

	if len(msg.Cc) > 0 {
		var ccAddrs []*gomail.Address
		for _, c := range msg.Cc {
			ccAddrs = append(ccAddrs, &gomail.Address{Address: c})
		}
		h.SetAddressList("Cc", ccAddrs)
	}

	if msg.InReplyTo != "" {
		h.SetMsgIDList("In-Reply-To", []string{msg.InReplyTo})
	}

	h.GenerateMessageID()

	mw, err := gomail.CreateWriter(w, h)
	if err != nil {
		return err
	}

	// Create inline body (text/plain + optional text/html)
	iw, err := mw.CreateInline()
	if err != nil {
		return err
	}

	var th gomail.InlineHeader
	th.Set("Content-Type", "text/plain; charset=utf-8")
	tw, err := iw.CreatePart(th)
	if err != nil {
		return err
	}
	io.WriteString(tw, msg.BodyText)
	tw.Close()

	if msg.BodyHTML != "" {
		var hh gomail.InlineHeader
		hh.Set("Content-Type", "text/html; charset=utf-8")
		hw, err := iw.CreatePart(hh)
		if err != nil {
			return err
		}
		io.WriteString(hw, msg.BodyHTML)
		hw.Close()
	}

	iw.Close()

	// Attachments
	for _, att := range msg.Attachments {
		var ah gomail.AttachmentHeader
		ah.SetFilename(att.Filename)
		if att.ContentType != "" {
			ah.Set("Content-Type", att.ContentType)
		}
		aw, err := mw.CreateAttachment(ah)
		if err != nil {
			return err
		}
		aw.Write(att.Data)
		aw.Close()
	}

	return mw.Close()
}

// ValidateSMTP tests that SMTP credentials are valid by connecting and authenticating.
func ValidateSMTP(host string, port int, username, password string) error {
	addr := net.JoinHostPort(host, strconv.Itoa(port))

	if port == 465 {
		conn, err := tls.DialWithDialer(
			&net.Dialer{Timeout: 30 * time.Second},
			"tcp", addr,
			&tls.Config{ServerName: host},
		)
		if err != nil {
			return fmt.Errorf("TLS connect: %w", err)
		}
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			conn.Close()
			return err
		}
		defer client.Close()

		auth := smtp.PlainAuth("", username, password, host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("auth failed: %w", err)
		}
		return client.Quit()
	}

	// STARTTLS
	conn, err := net.DialTimeout("tcp", addr, 30*time.Second)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer client.Close()

	if err := client.StartTLS(&tls.Config{ServerName: host}); err != nil {
		return fmt.Errorf("STARTTLS: %w", err)
	}

	auth := smtp.PlainAuth("", username, password, host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("auth failed: %w", err)
	}
	return client.Quit()
}
