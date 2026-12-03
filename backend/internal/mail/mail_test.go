package mail

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	raw, err := Build("invoices@example.com", Message{
		FromName: "Nadia Studio", ReplyTo: "nadia@example.com", To: "client@example.com",
		Subject: "Invoice INV-0001\r\nBcc: evil@example.com", Text: "Hi\nthere",
		AttachmentName: "INV-0001.pdf", Attachment: []byte("%PDF-1.4 test"),
	})
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if msg.Header.Get("Bcc") != "" {
		t.Fatal("header injection through subject")
	}
	subj, _ := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if !strings.HasPrefix(subj, "Invoice INV-0001") {
		t.Fatalf("subject %q", subj)
	}
	if got := msg.Header.Get("Reply-To"); got != "nadia@example.com" {
		t.Fatalf("reply-to %q", got)
	}
	_, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	mr := multipart.NewReader(msg.Body, params["boundary"])
	var parts []string
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(p) // multipart decodes quoted-printable only, so this is base64 text
		parts = append(parts, p.Header.Get("Content-Type")+"|"+string(b))
	}
	if len(parts) != 2 || !strings.HasPrefix(parts[1], "application/pdf") {
		t.Fatalf("parts %v", parts)
	}
}
