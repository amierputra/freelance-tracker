package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/jpeg" // DuitNow QR uploads
	_ "image/png"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/amierputra/freelance-tracker/backend/internal/mail"
	"github.com/amierputra/freelance-tracker/backend/internal/pdf"
)

// Manual sends per user per 24 hours. Sign-up is open, so this keeps the server from being used to spam.
const dailySendLimit = 30

// --- sending invoices ---

func (s *Server) sendInvoice(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct{ To, Message Opt[string] }
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx, u := r.Context(), uid(r)
	if err := s.throttle(fmt.Sprintf("send:%d", u)); err != nil { // burst cap on top of the daily one
		return err
	}
	inv, err := s.loadInvoice(r, s.DB, id)
	if err != nil {
		return err
	}
	if !in.To.Set || strings.TrimSpace(in.To.V) == "" {
		in.To = Opt[string]{Set: true, V: s.clientEmail(ctx, inv)}
	}
	e := errs{}
	e.email("to", &in.To, true, true)
	if in.To.V == "" {
		e["to"] = "Add the client's email"
	}
	e.text("message", &in.Message, 5000, false, false)
	if err := e.err(); err != nil {
		return err
	}
	var recent int
	if err := s.DB.QueryRow(ctx, "SELECT count(*) FROM invoice_emails WHERE user_id = $1 AND kind = 'invoice' AND sent_at > now() - interval '1 day'", u).
		Scan(&recent); err != nil {
		return err
	}
	if recent >= dailySendLimit {
		return httpErr(429, fmt.Sprintf("You can send up to %d invoices a day. Try again tomorrow.", dailySendLimit))
	}

	msg, err := s.invoiceMessage(ctx, u, inv, in.To.V, "", in.Message.V)
	if err != nil {
		return err
	}
	if err := s.mailer().Send(ctx, msg); err != nil {
		slog.Error("send invoice", "invoice", id, "err", err)
		return httpErr(502, "The email couldn't be sent. Check the server's email settings and try again.")
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO invoice_emails (user_id, invoice_id, kind, to_email) VALUES ($1, $2, 'invoice', $3)", u, id, in.To.V); err != nil {
			return err
		}
		if inv.Status != "draft" {
			return nil
		}
		if _, err := tx.Exec(ctx, "UPDATE invoices SET status = 'sent' WHERE id = $1 AND user_id = $2", id, u); err != nil {
			return err
		}
		return s.syncPayment(ctx, tx, u, inv, "sent")
	})
	if err != nil {
		return err
	}
	if inv, err = s.loadInvoice(r, s.DB, id); err != nil {
		return err
	}
	return writeJSON(w, 200, inv)
}

func (s *Server) mailer() mail.Sender {
	if s.Mail == nil {
		return mail.Log{}
	}
	return s.Mail
}

// clientEmail prefers the client's current email over the snapshot taken when the invoice was made.
func (s *Server) clientEmail(ctx context.Context, inv Invoice) string {
	var email string
	s.DB.QueryRow(ctx, "SELECT email FROM clients WHERE id = $1", inv.ClientID).Scan(&email) //nolint:errcheck
	if email == "" {
		email = inv.BillTo.Email
	}
	return email
}

func (s *Server) publicURL(token string) string {
	return strings.TrimRight(s.AppURL, "/") + "/i/" + token
}

// invoiceMessage builds the email for an invoice: a manual send (stage "") or a reminder stage.
func (s *Server) invoiceMessage(ctx context.Context, u int64, inv Invoice, to, stage, message string) (mail.Message, error) {
	b, err := s.renderPDF(ctx, u, inv)
	if err != nil {
		return mail.Message{}, err
	}
	from := inv.BillFrom.Name
	amount := pdf.Money(inv.Total)
	due := ""
	if inv.DueDate != nil {
		due = pdf.LongDate(*inv.DueDate)
	}
	var subject string
	switch {
	case stage == "":
		subject = fmt.Sprintf("Invoice %s from %s", inv.InvoiceNumber, from)
		if strings.TrimSpace(message) == "" {
			message = defaultInvoiceMessage(inv.InvoiceNumber, amount, due)
		}
	case stage == "before-3":
		subject = fmt.Sprintf("Reminder: invoice %s is due on %s", inv.InvoiceNumber, due)
		message = fmt.Sprintf("A friendly reminder that invoice %s for %s is due on %s.", inv.InvoiceNumber, amount, due)
	default:
		days, _ := daysBetween(*inv.DueDate, s.today())
		subject = fmt.Sprintf("Overdue: invoice %s was due on %s", inv.InvoiceNumber, due)
		message = fmt.Sprintf("A friendly reminder that invoice %s for %s was due on %s and is now %d %s overdue. "+
			"If you've already paid, thank you, and please ignore this email.", inv.InvoiceNumber, amount, due, days, plural(days, "day"))
	}
	text := fmt.Sprintf("Hi %s,\n\n%s\n\nView and download it online:\n%s\n\nThank you,\n%s\n",
		inv.BillTo.Name, strings.TrimSpace(message), s.publicURL(inv.PublicToken), from)
	return mail.Message{FromName: from, ReplyTo: inv.BillFrom.Email, To: to, Subject: subject, Text: text,
		AttachmentName: inv.InvoiceNumber + ".pdf", Attachment: b}, nil
}

func defaultInvoiceMessage(number, amount, due string) string {
	if due == "" {
		return fmt.Sprintf("Please find attached invoice %s for %s.", number, amount)
	}
	return fmt.Sprintf("Please find attached invoice %s for %s, due on %s.", number, amount, due)
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

func daysBetween(from, to string) (int, error) {
	a, err := time.Parse(time.DateOnly, from)
	if err != nil {
		return 0, err
	}
	b, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return 0, err
	}
	return int(b.Sub(a).Hours() / 24), nil
}

func (s *Server) resetPublicLink(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	tag, err := s.DB.Exec(r.Context(), `UPDATE invoices SET public_token = replace(gen_random_uuid()::text, '-', '') || replace(gen_random_uuid()::text, '-', '')
		WHERE id = $1 AND user_id = $2`, id, uid(r))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	inv, err := s.loadInvoice(r, s.DB, id)
	if err != nil {
		return err
	}
	return writeJSON(w, 200, inv)
}

// --- reminders ---

// reminderStage is the latest reminder due for an invoice; "" when none is due today.
// Only the latest is sent, so a reminder that was missed is skipped, not sent late.
func reminderStage(due, today string) string {
	days, err := daysBetween(due, today)
	switch {
	case err != nil:
		return ""
	case days >= 14:
		return "after-14"
	case days >= 7:
		return "after-7"
	case days >= 1:
		return "after-1"
	case days >= -3 && days < 0:
		return "before-3"
	}
	return ""
}

// RunReminders sends due reminders every 30 minutes, during the day in APP_TZ, until ctx ends.
func (s *Server) RunReminders(ctx context.Context) {
	t := time.NewTicker(30 * time.Minute)
	defer t.Stop()
	for {
		if h := time.Now().In(s.Loc).Hour(); h >= 9 && h < 20 {
			if n, err := s.SendReminders(ctx); err != nil {
				slog.Error("reminders", "err", err)
			} else if n > 0 {
				slog.Info("reminders sent", "count", n)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// SendReminders emails every reminder that is due now and returns how many went out.
func (s *Server) SendReminders(ctx context.Context) (int, error) {
	today := s.today()
	type due struct {
		ID, UserID int64
		DueDate    string
		Email      string
	}
	rows, err := list[due](ctx, s.DB, `SELECT i.id, i.user_id, i.due_date::text AS due_date,
		coalesce(nullif(c.email, ''), i.bill_to->>'email', '') AS email
		FROM invoices i JOIN settings st ON st.user_id = i.user_id JOIN clients c ON c.id = i.client_id
		WHERE st.reminders_enabled AND i.status = 'sent' AND i.due_date IS NOT NULL
		AND i.due_date <= $1::date + 3 AND i.due_date >= $1::date - 60`, today)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, d := range rows {
		stage := reminderStage(d.DueDate, today)
		if stage == "" || d.Email == "" {
			continue
		}
		// Claim the stage first so two servers never send the same reminder.
		var claim int64
		err := s.DB.QueryRow(ctx, `INSERT INTO invoice_emails (user_id, invoice_id, kind, stage, to_email) VALUES ($1, $2, 'reminder', $3, $4)
			ON CONFLICT (invoice_id, stage) DO NOTHING RETURNING id`, d.UserID, d.ID, stage, d.Email).Scan(&claim)
		if err == pgx.ErrNoRows {
			continue
		} else if err != nil {
			return sent, err
		}
		inv, err := s.invoiceFor(ctx, s.DB, d.UserID, d.ID)
		var msg mail.Message
		if err == nil {
			msg, err = s.invoiceMessage(ctx, d.UserID, inv, d.Email, stage, "")
		}
		if err == nil {
			err = s.mailer().Send(ctx, msg)
		}
		if err != nil {
			// Release the claim so the next run retries.
			s.DB.Exec(ctx, "DELETE FROM invoice_emails WHERE id = $1", claim) //nolint:errcheck
			slog.Error("reminder", "invoice", d.ID, "stage", stage, "err", err)
			continue
		}
		sent++
	}
	return sent, nil
}

// --- public invoice links ---

type PublicInvoice struct {
	InvoiceNumber string     `json:"invoiceNumber"`
	IssueDate     string     `json:"issueDate"`
	DueDate       *string    `json:"dueDate"`
	Status        string     `json:"status"`
	Overdue       bool       `json:"overdue"`
	Subtotal      float64    `json:"subtotal"`
	Total         float64    `json:"total"`
	Currency      string     `json:"currency"`
	LineItems     []LineItem `json:"lineItems"`
	Notes         string     `json:"notes"`
	BillFrom      BillFrom   `json:"billFrom"`
	BillTo        Party      `json:"billTo"`
	HasDuitNowQR  bool       `json:"hasDuitNowQr"`
}

// byToken finds an invoice by its public token; the token is the only credential.
func (s *Server) byToken(r *http.Request) (Invoice, int64, error) {
	key := "token:" + s.clientIP(r)
	if s.limiter.blocked(key) {
		return Invoice{}, 0, httpErr(429, "Too many requests. Try again in a few minutes.")
	}
	token := r.PathValue("token")
	if len(token) != 64 {
		s.limiter.fail(key)
		return Invoice{}, 0, errNotFound
	}
	var u, id int64
	if err := s.DB.QueryRow(r.Context(), "SELECT user_id, id FROM invoices WHERE public_token = $1", token).Scan(&u, &id); err != nil {
		s.limiter.fail(key) // only misses count, so real clients viewing their invoice are never throttled
		return Invoice{}, 0, err
	}
	inv, err := s.invoiceFor(r.Context(), s.DB, u, id)
	return inv, u, err
}

func publicHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Robots-Tag", "noindex")
}

func (s *Server) publicInvoice(w http.ResponseWriter, r *http.Request) error {
	inv, u, err := s.byToken(r)
	if err != nil {
		return err
	}
	var hasQR bool
	if err := s.DB.QueryRow(r.Context(), "SELECT duitnow_qr IS NOT NULL FROM settings WHERE user_id = $1", u).Scan(&hasQR); err != nil {
		return err
	}
	publicHeaders(w)
	return writeJSON(w, 200, PublicInvoice{InvoiceNumber: inv.InvoiceNumber, IssueDate: inv.IssueDate, DueDate: inv.DueDate,
		Status: inv.Status, Overdue: inv.Overdue, Subtotal: inv.Subtotal, Total: inv.Total, Currency: inv.Currency,
		LineItems: inv.LineItems, Notes: inv.Notes, BillFrom: inv.BillFrom, BillTo: inv.BillTo, HasDuitNowQR: hasQR})
}

func (s *Server) publicInvoicePDF(w http.ResponseWriter, r *http.Request) error {
	inv, u, err := s.byToken(r)
	if err != nil {
		return err
	}
	publicHeaders(w)
	return s.writePDF(w, r, u, inv)
}

func (s *Server) publicDuitNowQR(w http.ResponseWriter, r *http.Request) error {
	_, u, err := s.byToken(r)
	if err != nil {
		return err
	}
	publicHeaders(w)
	return s.writeQR(w, r.Context(), u)
}

// --- DuitNow QR ---

func (s *Server) writeQR(w http.ResponseWriter, ctx context.Context, u int64) error {
	var b []byte
	if err := s.DB.QueryRow(ctx, "SELECT duitnow_qr FROM settings WHERE user_id = $1", u).Scan(&b); err != nil {
		return err
	}
	if b == nil {
		return errNotFound
	}
	w.Header().Set("Content-Type", http.DetectContentType(b))
	w.Header().Set("Cache-Control", "private, no-store")
	_, err := w.Write(b)
	return err
}

func (s *Server) getDuitNowQR(w http.ResponseWriter, r *http.Request) error {
	return s.writeQR(w, r.Context(), uid(r))
}

// putDuitNowQR takes { image: "data:image/png;base64,..." } (or bare base64) of a PNG or JPEG up to 512 KB.
func (s *Server) putDuitNowQR(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Image string }
	if err := decode(r, &in); err != nil {
		return err
	}
	data := in.Image
	if i := strings.Index(data, ","); strings.HasPrefix(data, "data:") && i > 0 {
		data = data[i+1:]
	}
	b, err := base64.StdEncoding.DecodeString(data)
	if err != nil || len(b) == 0 {
		return fieldErr("image", "Upload a PNG or JPEG image")
	}
	if len(b) > 512<<10 {
		return fieldErr("image", "Image must be 512 KB or smaller")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || (format != "png" && format != "jpeg") {
		return fieldErr("image", "Upload a PNG or JPEG image")
	}
	if cfg.Width > 4000 || cfg.Height > 4000 || cfg.Width < 50 || cfg.Height < 50 {
		return fieldErr("image", "Image must be between 50 and 4000 pixels wide and tall")
	}
	if _, err := s.DB.Exec(r.Context(), "UPDATE settings SET duitnow_qr = $1, updated_at = now() WHERE user_id = $2", b, uid(r)); err != nil {
		return err
	}
	return s.getSettings(w, r)
}

func (s *Server) deleteDuitNowQR(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.DB.Exec(r.Context(), "UPDATE settings SET duitnow_qr = NULL, updated_at = now() WHERE user_id = $1", uid(r)); err != nil {
		return err
	}
	return noContent(w)
}
