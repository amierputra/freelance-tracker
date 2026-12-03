package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"strings"
	"sync"
	"testing"

	"github.com/amierputra/freelance-tracker/backend/internal/mail"
)

type fakeMail struct {
	mu   sync.Mutex
	sent []mail.Message
	fail bool
}

func (f *fakeMail) Send(_ context.Context, m mail.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return errors.New("smtp down")
	}
	f.sent = append(f.sent, m)
	return nil
}

func (e *env) fakeMail() *fakeMail {
	f := &fakeMail{}
	e.srv.Mail, e.srv.AppURL = f, "https://app.test"
	return f
}

func TestSendInvoice(t *testing.T) {
	e := setup(t)
	fm := e.fakeMail()
	a := e.user("a@example.com")
	a.call("PATCH", "/api/settings", obj{"businessName": "Ali Studio", "businessEmail": "ali@studio.my"}, 200)
	f := a.fixture()
	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": f.payment["id"]}, 201)

	sent := a.call("POST", "/api/invoices/"+id(inv)+"/send", obj{}, 200)
	eq(t, "status", sent["status"], "sent")
	eq(t, "history", len(sent["emails"].([]any)), 1)
	eq(t, "history to", sent["emails"].([]any)[0].(obj)["toEmail"], "ap@acme.my")
	eq(t, "payment synced", a.list("/api/payments?filter=all&projectId=" + id(f.project))[0].(obj)["status"], "sent")

	m := fm.sent[0]
	eq(t, "to", m.To, "ap@acme.my")
	eq(t, "reply-to", m.ReplyTo, "ali@studio.my")
	eq(t, "subject", m.Subject, "Invoice INV-0001 from Ali Studio")
	eq(t, "attachment", string(m.Attachment[:4]), "%PDF")
	if !strings.Contains(m.Text, "https://app.test/i/"+inv["publicToken"].(string)) || !strings.Contains(m.Text, "RM 1,500.00") {
		t.Errorf("text: %s", m.Text)
	}

	// Explicit recipient and message; a sent invoice stays sent.
	a.call("POST", "/api/invoices/"+id(inv)+"/send", obj{"to": "Boss@Acme.my", "message": "Here you go"}, 200)
	eq(t, "custom to", fm.sent[1].To, "boss@acme.my")
	if !strings.Contains(fm.sent[1].Text, "Here you go") {
		t.Errorf("custom message missing: %s", fm.sent[1].Text)
	}
	a.call("POST", "/api/invoices/"+id(inv)+"/send", obj{"to": "not-an-email"}, 422)

	// No email anywhere -> field error.
	c2 := a.call("POST", "/api/clients", obj{"name": "No Email"}, 201)
	p2 := a.call("POST", "/api/projects", obj{"clientId": c2["id"], "title": "P"}, 201)
	inv2 := a.call("POST", "/api/invoices", obj{"projectId": p2["id"], "lineItems": []obj{{"description": "x", "amount": 10}}}, 201)
	eq(t, "no email", a.call("POST", "/api/invoices/"+id(inv2)+"/send", obj{}, 422)["fields"].(obj)["to"], "Add the client's email")

	// Another tenant can't send it; SMTP failure leaves it draft.
	e.user("b@example.com").call("POST", "/api/invoices/"+id(inv)+"/send", obj{}, 404)
	fm.fail = true
	a.call("POST", "/api/invoices/"+id(inv2)+"/send", obj{"to": "x@y.my"}, 502)
	eq(t, "still draft", a.call("GET", "/api/invoices/"+id(inv2), nil, 200)["status"], "draft")
	fm.fail = false

	// Daily cap.
	if _, err := e.srv.DB.Exec(context.Background(), `INSERT INTO invoice_emails (user_id, invoice_id, kind, to_email)
		SELECT 1, $1, 'invoice', 'x@y.my' FROM generate_series(1, 30)`, inv["id"]); err != nil {
		t.Fatal(err)
	}
	a.call("POST", "/api/invoices/"+id(inv)+"/send", obj{}, 429)
}

func TestReminderStage(t *testing.T) {
	due := "2026-06-15"
	for today, want := range map[string]string{
		"2026-06-11": "", "2026-06-12": "before-3", "2026-06-14": "before-3", "2026-06-15": "",
		"2026-06-16": "after-1", "2026-06-21": "after-1", "2026-06-22": "after-7", "2026-06-29": "after-14", "2026-09-01": "after-14",
	} {
		if got := reminderStage(due, today); got != want {
			t.Errorf("reminderStage(%s, %s) = %q, want %q", due, today, got, want)
		}
	}
}

func TestSendReminders(t *testing.T) {
	e := setup(t)
	fm := e.fakeMail()
	ctx := context.Background()
	a := e.user("a@example.com")
	f := a.fixture()
	newInv := func(due string, status string) obj {
		inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "dueDate": due, "lineItems": []obj{{"description": "x", "amount": 100}}}, 201)
		a.call("PATCH", "/api/invoices/"+id(inv), obj{"status": status}, 200)
		return inv
	}
	late := newInv(e.day(-8), "sent")
	soon := newInv(e.day(2), "sent")
	newInv(e.day(-8), "draft")
	newInv(e.day(-8), "paid")
	newInv(e.day(10), "sent")

	run := func() int {
		n, err := e.srv.SendReminders(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	eq(t, "off by default", run(), 0)
	a.call("PATCH", "/api/settings", obj{"remindersEnabled": true}, 200)

	fm.fail = true
	eq(t, "failure not counted", run(), 0)
	fm.fail = false
	eq(t, "retried after failure", run(), 2)
	eq(t, "deduped", run(), 0)

	subjects := fm.sent[0].Subject + " | " + fm.sent[1].Subject
	if !strings.Contains(subjects, "Overdue: invoice "+late["invoiceNumber"].(string)) || !strings.Contains(subjects, "Reminder: invoice "+soon["invoiceNumber"].(string)) {
		t.Errorf("subjects: %s", subjects)
	}
	if !strings.Contains(fm.sent[0].Text+fm.sent[1].Text, "8 days overdue") {
		t.Errorf("overdue text missing")
	}
	h := a.call("GET", "/api/invoices/"+id(late), nil, 200)["emails"].([]any)[0].(obj)
	eq(t, "history kind", h["kind"], "reminder")
	eq(t, "history stage", h["stage"], "after-7")
}

func testQR(t *testing.T) string {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 120, 120))); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

func TestPublicLinkAndQR(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": f.payment["id"]}, 201)
	token := inv["publicToken"].(string)
	eq(t, "token length", len(token), 64)

	anon := e.anon()
	pub := anon.call("GET", "/api/public/invoices/"+token, nil, 200)
	eq(t, "public number", pub["invoiceNumber"], "INV-0001")
	eq(t, "public total", pub["total"], 1500)
	eq(t, "no qr yet", pub["hasDuitNowQr"], false)
	if _, ok := pub["clientId"]; ok {
		t.Error("public view leaks internal ids")
	}
	res, b := anon.raw("GET", "/api/public/invoices/"+token+"/pdf", nil)
	eq(t, "public pdf", res.StatusCode, 200)
	eq(t, "pdf bytes", string(b[:4]), "%PDF")
	eq(t, "noindex", res.Header.Get("X-Robots-Tag"), "noindex")
	anon.call("GET", "/api/public/invoices/"+strings.Repeat("0", 64), nil, 404)
	anon.call("GET", "/api/public/invoices/short", nil, 404)
	anon.call("GET", "/api/public/invoices/"+token+"/duitnow-qr", nil, 404)

	// DuitNow QR upload.
	a.call("PUT", "/api/settings/duitnow-qr", obj{"image": "data:image/png;base64,bm90IGFuIGltYWdl"}, 422)
	eq(t, "settings flag", a.call("PUT", "/api/settings/duitnow-qr", obj{"image": testQR(t)}, 200)["hasDuitNowQr"], true)
	res, _ = anon.raw("GET", "/api/public/invoices/"+token+"/duitnow-qr", nil)
	eq(t, "public qr", res.Header.Get("Content-Type"), "image/png")
	eq(t, "public flag", anon.call("GET", "/api/public/invoices/"+token, nil, 200)["hasDuitNowQr"], true)
	res, _ = a.raw("GET", "/api/invoices/"+id(inv)+"/pdf", nil)
	eq(t, "pdf with qr", res.StatusCode, 200)
	e.user("b@example.com").call("GET", "/api/settings/duitnow-qr", nil, 404)

	// Reset revokes the old link.
	fresh := a.call("POST", "/api/invoices/"+id(inv)+"/public-link/reset", nil, 200)["publicToken"].(string)
	anon.call("GET", "/api/public/invoices/"+token, nil, 404)
	anon.call("GET", "/api/public/invoices/"+fresh, nil, 200)
	e.user("c@example.com").call("POST", "/api/invoices/"+id(inv)+"/public-link/reset", nil, 404)

	a.call("DELETE", "/api/settings/duitnow-qr", nil, 204)
	a.call("GET", "/api/settings/duitnow-qr", nil, 404)
}

func TestForecast(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture() // 1,500 undated deposit; 2 h unbilled at RM 100
	p := f.project["id"]
	for _, pay := range []obj{
		{"amount": 100, "dueDate": e.day(0)}, {"amount": 200, "dueDate": e.day(40)}, {"amount": 300, "dueDate": e.day(80)},
		{"amount": 400, "dueDate": e.day(120)}, {"amount": 50, "dueDate": e.day(-3)}, {"amount": 999, "dueDate": e.day(5), "status": "paid"},
	} {
		pay["projectId"] = p
		a.call("POST", "/api/payments", pay, 201)
	}
	fc := a.call("GET", "/api/dashboard", nil, 200)["forecast"].(obj)
	eq(t, "next30", fc["next30"], 100)
	eq(t, "next60", fc["next60"], 300)
	eq(t, "next90", fc["next90"], 600)
	eq(t, "overdue", fc["overdue"], 50)
	eq(t, "undated", fc["undated"], 1500)
	eq(t, "unbilled", fc["unbilled"], 200)
	weeks := fc["weeks"].([]any)
	eq(t, "weeks", len(weeks), 13)
	eq(t, "week 0", weeks[0].(obj)["total"], 100)
	eq(t, "week 0 start", weeks[0].(obj)["start"], e.day(0))
	eq(t, "week 5", weeks[5].(obj)["total"], 200)
}
