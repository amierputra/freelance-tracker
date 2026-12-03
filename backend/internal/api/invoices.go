package api

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/amierputra/freelance-tracker/backend/internal/pdf"
)

type (
	LineItem = pdf.LineItem
	Party    = pdf.Party
	BillFrom = pdf.BillFrom
)

type InvoiceSummary struct {
	ID            int64     `json:"id"`
	InvoiceNumber string    `json:"invoiceNumber"`
	ClientID      int64     `json:"clientId"`
	ProjectID     int64     `json:"projectId"`
	PaymentID     *int64    `json:"paymentId"`
	IssueDate     string    `json:"issueDate"`
	DueDate       *string   `json:"dueDate"`
	Subtotal      float64   `json:"subtotal"`
	Total         float64   `json:"total"`
	Currency      string    `json:"currency"`
	Status        string    `json:"status"`
	Overdue       bool      `json:"overdue"`
	CreatedAt     time.Time `json:"createdAt"`
	ClientName    string    `json:"clientName"`
	ProjectTitle  string    `json:"projectTitle"`
}

type Invoice struct {
	InvoiceSummary
	LineItems   []LineItem     `json:"lineItems"`
	Notes       string         `json:"notes"`
	BillFrom    BillFrom       `json:"billFrom"`
	BillTo      Party          `json:"billTo"`
	PublicToken string         `json:"publicToken"`
	Emails      []InvoiceEmail `json:"emails" db:"-"`
}

type InvoiceEmail struct {
	Kind    string    `json:"kind"`
	Stage   *string   `json:"stage"`
	ToEmail string    `json:"toEmail"`
	SentAt  time.Time `json:"sentAt"`
}

const invoiceSummaryCols = `i.id, i.invoice_number, i.client_id, i.project_id, i.payment_id,
	i.issue_date::text AS issue_date, i.due_date::text AS due_date, i.subtotal::float8 AS subtotal,
	i.total::float8 AS total, i.currency, i.status,
	coalesce(i.status = 'sent' AND i.due_date < $2::date, false) AS overdue, i.created_at,
	c.name AS client_name, pr.title AS project_title`

const invoiceFrom = ` FROM invoices i JOIN clients c ON c.id = i.client_id JOIN projects pr ON pr.id = i.project_id WHERE i.user_id = $1`

// invoiceSummarySQL binds $1 = user, $2 = today.
const invoiceSummarySQL = "SELECT " + invoiceSummaryCols + invoiceFrom

const invoiceSQL = "SELECT " + invoiceSummaryCols + ", i.line_items, i.notes, i.bill_from, i.bill_to, i.public_token" + invoiceFrom + " AND i.id = $3"

func (s *Server) loadInvoice(r *http.Request, q querier, id int64) (Invoice, error) {
	return s.invoiceFor(r.Context(), q, uid(r), id)
}

func (s *Server) invoiceFor(ctx context.Context, q querier, u, id int64) (Invoice, error) {
	inv, err := one[Invoice](ctx, q, invoiceSQL, u, s.today(), id)
	if err != nil {
		return inv, err
	}
	inv.Emails, err = list[InvoiceEmail](ctx, q, "SELECT kind, stage, to_email, sent_at FROM invoice_emails WHERE invoice_id = $1 ORDER BY sent_at DESC, id DESC", id)
	return inv, err
}

func (s *Server) listInvoices(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	cond := map[string]string{
		"":        "true",
		"draft":   "i.status = 'draft'",
		"sent":    "i.status = 'sent'",
		"paid":    "i.status = 'paid'",
		"overdue": "i.status = 'sent' AND i.due_date < $2::date",
	}[q.Get("status")]
	if cond == "" {
		return fieldErr("status", "Must be one of draft, sent, paid, overdue")
	}
	rows, err := list[InvoiceSummary](r.Context(), s.DB, invoiceSummarySQL+" AND "+cond+`
		AND ($3 = '' OR i.invoice_number ILIKE $4 OR c.name ILIKE $4 OR pr.title ILIKE $4)
		ORDER BY i.issue_date DESC, i.id DESC`, uid(r), s.today(), q.Get("q"), likePattern(q.Get("q")))
	if err != nil {
		return err
	}
	return writeJSON(w, 200, rows)
}

func (s *Server) getInvoice(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	inv, err := s.loadInvoice(r, s.DB, id)
	if err != nil {
		return err
	}
	return writeJSON(w, 200, inv)
}

// validateLines checks line items and returns their total.
func validateLines(e errs, o *Opt[[]LineItem]) float64 {
	if !o.Set {
		return 0
	}
	if o.Null || len(o.V) == 0 {
		e["lineItems"] = "Add at least one line item"
		return 0
	}
	if len(o.V) > 100 {
		e["lineItems"] = "At most 100 line items"
		return 0
	}
	var total float64
	for i := range o.V {
		li := &o.V[i]
		d := Opt[string]{Set: true, V: li.Description}
		e.text(fmt.Sprintf("lineItems.%d.description", i), &d, 500, true, true)
		li.Description = d.V
		li.Amount = round2(li.Amount)
		if math.IsNaN(li.Amount) || math.Abs(li.Amount) >= 1e10 {
			e[fmt.Sprintf("lineItems.%d.amount", i)] = "Invalid amount"
		}
		total += li.Amount
	}
	total = round2(total)
	if _, bad := e["lineItems"]; !bad && (total <= 0 || total >= 1e10) { // NUMERIC(12,2)
		e["lineItems"] = "Invoice total must be more than 0 and less than 10,000,000,000"
	}
	return total
}

type invoiceInput struct {
	ProjectID, PaymentID              Opt[int64]
	IssueDate, DueDate, Notes, Status Opt[string]
	LineItems                         Opt[[]LineItem]
}

func (in *invoiceInput) validate(e errs) float64 {
	e.date("issueDate", &in.IssueDate, false)
	e.date("dueDate", &in.DueDate, true)
	e.text("notes", &in.Notes, 2000, false, false)
	e.enum("status", in.Status, "draft", "sent", "paid")
	return validateLines(e, &in.LineItems)
}

func (s *Server) createInvoice(w http.ResponseWriter, r *http.Request) error {
	var in invoiceInput
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx, u, today := r.Context(), uid(r), s.today()
	e := errs{}
	total := in.validate(e)

	var project struct {
		Title    string
		ClientID int64
	}
	if !in.ProjectID.has() {
		e["projectId"] = "Required"
	} else if err := s.DB.QueryRow(ctx, "SELECT title, client_id FROM projects WHERE id = $1 AND user_id = $2", in.ProjectID.V, u).
		Scan(&project.Title, &project.ClientID); err == pgx.ErrNoRows {
		e["projectId"] = "Project not found"
	} else if err != nil {
		return err
	}

	if in.PaymentID.has() {
		var label string
		var amount float64
		var projectID int64
		err := s.DB.QueryRow(ctx, "SELECT label, amount::float8, project_id FROM payments WHERE id = $1 AND user_id = $2", in.PaymentID.V, u).
			Scan(&label, &amount, &projectID)
		switch {
		case err == pgx.ErrNoRows:
			e["paymentId"] = "Payment not found"
		case err != nil:
			return err
		case in.ProjectID.has() && projectID != in.ProjectID.V:
			e["paymentId"] = "Payment belongs to another project"
		case !in.LineItems.Set:
			in.LineItems = Opt[[]LineItem]{Set: true, V: []LineItem{{Description: project.Title + " - " + label, Amount: amount}}}
			total = amount
		}
	} else if !in.LineItems.Set {
		e["lineItems"] = "Add at least one line item or pick a payment"
	}
	if err := e.err(); err != nil {
		return err
	}

	var inv Invoice
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var st Settings
		var userName string
		err := tx.QueryRow(ctx, `UPDATE settings SET next_invoice_number = next_invoice_number + 1 WHERE user_id = $1
			RETURNING next_invoice_number - 1, invoice_prefix, invoice_notes, payment_terms_days, business_name, business_email,
			business_phone, business_address, bank_name, bank_account_name, bank_account_number,
			(SELECT name FROM users WHERE id = $1)`, u).
			Scan(&st.NextInvoiceNumber, &st.InvoicePrefix, &st.InvoiceNotes, &st.PaymentTermsDays, &st.BusinessName, &st.BusinessEmail,
				&st.BusinessPhone, &st.BusinessAddress, &st.BankName, &st.BankAccountName, &st.BankAccountNumber, &userName)
		if err != nil {
			return err
		}
		number := fmt.Sprintf("%s-%04d", st.InvoicePrefix, st.NextInvoiceNumber)

		issue := today
		if in.IssueDate.has() {
			issue = in.IssueDate.V
		}
		due := in.DueDate.V
		if !in.DueDate.has() {
			t, _ := time.Parse(time.DateOnly, issue)
			due = t.AddDate(0, 0, st.PaymentTermsDays).Format(time.DateOnly)
		}
		notes := st.InvoiceNotes
		if in.Notes.Set {
			notes = in.Notes.V
		}
		from := BillFrom{Party: Party{Name: st.BusinessName, Email: st.BusinessEmail, Phone: st.BusinessPhone, Address: st.BusinessAddress},
			BankName: st.BankName, BankAccountName: st.BankAccountName, BankAccountNumber: st.BankAccountNumber}
		if from.Name == "" {
			from.Name = userName
		}
		var to Party
		if err := tx.QueryRow(ctx, "SELECT name, company, email, phone FROM clients WHERE id = $1", project.ClientID).
			Scan(&to.Name, &to.Company, &to.Email, &to.Phone); err != nil {
			return err
		}
		var id int64
		err = tx.QueryRow(ctx, `INSERT INTO invoices (user_id, invoice_number, client_id, project_id, payment_id, issue_date, due_date,
			subtotal, total, line_items, notes, bill_from, bill_to) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8, $9, $10, $11, $12) RETURNING id`,
			u, number, project.ClientID, in.ProjectID.V, nullableID(in.PaymentID), issue, due, total, in.LineItems.V, notes, from, to).Scan(&id)
		if isUniqueViolation(err) {
			return httpErr(409, fmt.Sprintf("Invoice number %s already exists; raise the next number in settings", number))
		} else if err != nil {
			return err
		}
		inv, err = s.loadInvoice(r, tx, id)
		return err
	})
	if err != nil {
		return err
	}
	return writeJSON(w, 201, inv)
}

func nullableID(o Opt[int64]) any {
	if !o.has() {
		return nil
	}
	return o.V
}

func (s *Server) updateInvoice(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in invoiceInput
	if err := decode(r, &in); err != nil {
		return err
	}
	e := errs{}
	total := in.validate(e)
	if err := e.err(); err != nil {
		return err
	}
	ctx, u := r.Context(), uid(r)
	var inv Invoice
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		cur, err := s.loadInvoice(r, tx, id)
		if err != nil {
			return err
		}
		c := cols{}
		if in.Status.Set {
			c.set("status", in.Status.V)
		}
		if in.IssueDate.Set {
			c.set("issue_date", in.IssueDate.V)
		}
		if in.DueDate.Set {
			c.set("due_date", nullable(in.DueDate))
		}
		if in.Notes.Set {
			c.set("notes", in.Notes.V)
		}
		if in.LineItems.Set {
			c.set("line_items", in.LineItems.V)
			c.set("subtotal", total)
			c.set("total", total)
		}
		if set, ok := c.update(); ok {
			ph := c.where(id, u)
			if _, err := tx.Exec(ctx, "UPDATE invoices SET "+set+" WHERE id = "+ph[0]+" AND user_id = "+ph[1], c.args...); err != nil {
				return err
			}
		}
		if in.Status.Set {
			if err := s.syncPayment(ctx, tx, u, cur, in.Status.V); err != nil {
				return err
			}
		}
		inv, err = s.loadInvoice(r, tx, id)
		return err
	})
	if err != nil {
		return err
	}
	return writeJSON(w, 200, inv)
}

// syncPayment moves the invoice's linked payment forward when the invoice becomes sent or paid.
func (s *Server) syncPayment(ctx context.Context, q querier, u int64, cur Invoice, status string) error {
	if cur.PaymentID == nil || status == cur.Status {
		return nil
	}
	var err error
	switch status {
	case "sent":
		_, err = q.Exec(ctx, "UPDATE payments SET status = 'sent', updated_at = now() WHERE id = $1 AND user_id = $2 AND status = 'pending'",
			*cur.PaymentID, u)
	case "paid":
		_, err = q.Exec(ctx, "UPDATE payments SET status = 'paid', paid_date = $3, updated_at = now() WHERE id = $1 AND user_id = $2 AND status <> 'paid'",
			*cur.PaymentID, u, s.today())
	}
	return err
}

func (s *Server) deleteInvoice(w http.ResponseWriter, r *http.Request) error {
	return s.deleteOwned(w, r, "invoices")
}

func (s *Server) invoicePDF(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	inv, err := s.loadInvoice(r, s.DB, id)
	if err != nil {
		return err
	}
	return s.writePDF(w, r, uid(r), inv)
}

func (s *Server) renderPDF(ctx context.Context, u int64, inv Invoice) ([]byte, error) {
	var qr []byte
	if err := s.DB.QueryRow(ctx, "SELECT duitnow_qr FROM settings WHERE user_id = $1", u).Scan(&qr); err != nil {
		return nil, err
	}
	return pdf.Render(pdf.Invoice{Number: inv.InvoiceNumber, Status: inv.Status, IssueDate: inv.IssueDate, DueDate: inv.DueDate,
		From: inv.BillFrom, To: inv.BillTo, Lines: inv.LineItems, Subtotal: inv.Subtotal, Total: inv.Total, Notes: inv.Notes, QR: qr})
}

func (s *Server) writePDF(w http.ResponseWriter, r *http.Request, u int64, inv Invoice) error {
	b, err := s.renderPDF(r.Context(), u, inv)
	if err != nil {
		return err
	}
	disp := "inline"
	if r.URL.Query().Get("download") == "1" {
		disp = "attachment"
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename=%q", disp, inv.InvoiceNumber+".pdf"))
	w.Header().Set("Cache-Control", "private, no-store")
	_, err = w.Write(b)
	return err
}
