// Package mail sends plain-text email with an optional attachment.
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"log/slog"
	"mime"
	"mime/multipart"
	"net"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

type Message struct {
	FromName, ReplyTo, To, Subject, Text string
	AttachmentName                       string
	Attachment                           []byte
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}

// Log prints emails instead of sending them; used when SMTP isn't configured.
type Log struct{}

func (Log) Send(_ context.Context, m Message) error {
	slog.Info("email (not sent: SMTP not configured)", "to", m.To, "subject", m.Subject, "attachment", m.AttachmentName, "body", m.Text)
	return nil
}

type SMTP struct {
	Host, Port, Username, Password string
	From                           string // envelope and From address, e.g. invoices@example.com
}

func (s SMTP) Send(ctx context.Context, m Message) error {
	msg, err := Build(s.From, m)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	addr := net.JoinHostPort(s.Host, s.Port)
	var conn net.Conn
	if s.Port == "465" { // implicit TLS
		conn, err = (&tls.Dialer{Config: &tls.Config{ServerName: s.Host}}).DialContext(ctx, "tcp", addr)
	} else {
		conn, err = (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return err
	}
	if dl, ok := ctx.Deadline(); ok {
		conn.SetDeadline(dl) //nolint:errcheck
	}
	c, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); ok && s.Port != "465" {
		if err := c.StartTLS(&tls.Config{ServerName: s.Host}); err != nil {
			return err
		}
	}
	if s.Username != "" {
		if err := c.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return err
		}
	}
	if err := c.Mail(s.From); err != nil {
		return err
	}
	if err := c.Rcpt(m.To); err != nil {
		return err
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write(msg); err != nil {
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// Build renders the RFC 5322 message: a text part plus an optional attachment.
func Build(from string, m Message) ([]byte, error) {
	var b bytes.Buffer
	h := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	// Header values come from user input; drop line breaks so nothing can inject headers.
	clean := func(s string) string { return strings.NewReplacer("\r", " ", "\n", " ").Replace(s) }
	fromHdr := from
	if m.FromName != "" {
		fromHdr = mime.QEncoding.Encode("utf-8", clean(m.FromName)) + " <" + from + ">"
	}
	h("From", fromHdr)
	h("To", clean(m.To))
	if m.ReplyTo != "" {
		h("Reply-To", clean(m.ReplyTo))
	}
	h("Subject", mime.QEncoding.Encode("utf-8", clean(m.Subject)))
	h("Date", time.Now().Format(time.RFC1123Z))
	h("Message-ID", fmt.Sprintf("<%s@%s>", rand.Text(), domainOf(from)))
	h("MIME-Version", "1.0")

	mw := multipart.NewWriter(&b)
	h("Content-Type", "multipart/mixed; boundary="+mw.Boundary())
	b.WriteString("\r\n")
	part := func(hdr textproto.MIMEHeader, body []byte) error {
		hdr.Set("Content-Transfer-Encoding", "base64")
		w, err := mw.CreatePart(hdr)
		if err != nil {
			return err
		}
		enc := base64.StdEncoding.EncodeToString(body)
		for len(enc) > 76 {
			fmt.Fprintf(w, "%s\r\n", enc[:76])
			enc = enc[76:]
		}
		_, err = fmt.Fprintf(w, "%s\r\n", enc)
		return err
	}
	if err := part(textproto.MIMEHeader{"Content-Type": {"text/plain; charset=utf-8"}}, []byte(strings.ReplaceAll(m.Text, "\n", "\r\n"))); err != nil {
		return nil, err
	}
	if len(m.Attachment) > 0 {
		name := mime.QEncoding.Encode("utf-8", clean(m.AttachmentName))
		if err := part(textproto.MIMEHeader{
			"Content-Type":        {"application/pdf; name=\"" + name + "\""},
			"Content-Disposition": {"attachment; filename=\"" + name + "\""},
		}, m.Attachment); err != nil {
			return nil, err
		}
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func domainOf(addr string) string {
	if i := strings.LastIndexByte(addr, '@'); i >= 0 {
		return addr[i+1:]
	}
	return "localhost"
}
