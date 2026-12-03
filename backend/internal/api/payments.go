package api

import (
	"net/http"
	"strconv"
	"time"
)

type Payment struct {
	ID        int64     `json:"id"`
	ProjectID int64     `json:"projectId"`
	Label     string    `json:"label"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	DueDate   *string   `json:"dueDate"`
	PaidDate  *string   `json:"paidDate"`
	CreatedAt time.Time `json:"createdAt"`
	Overdue   bool      `json:"overdue"`
	InvoiceID *int64    `json:"invoiceId"`
}

// paymentCols selects from "payments p"; queries using it bind $2 = today.
const paymentCols = `p.id, p.project_id, p.label, p.amount::float8 AS amount, p.status,
	p.due_date::text AS due_date, p.paid_date::text AS paid_date, p.created_at,
	coalesce(p.status <> 'paid' AND p.due_date < $2::date, false) AS overdue,
	(SELECT max(i.id) FROM invoices i WHERE i.payment_id = p.id) AS invoice_id`

func (s *Server) listPayments(w http.ResponseWriter, r *http.Request) error {
	type row struct {
		Payment
		ProjectTitle  string  `json:"projectTitle"`
		ClientID      int64   `json:"clientId"`
		ClientName    string  `json:"clientName"`
		InvoiceNumber *string `json:"invoiceNumber"`
		InvoiceStatus *string `json:"invoiceStatus"`
	}
	q := r.URL.Query()
	cond := map[string]string{
		"":        "p.status <> 'paid'",
		"open":    "p.status <> 'paid'",
		"overdue": "p.status <> 'paid' AND p.due_date < $2::date",
		"paid":    "p.status = 'paid'",
		"all":     "true",
	}[q.Get("filter")]
	if cond == "" {
		return fieldErr("filter", "Must be one of open, overdue, paid, all")
	}
	projectID, _ := strconv.ParseInt(q.Get("projectId"), 10, 64)
	clientID, _ := strconv.ParseInt(q.Get("clientId"), 10, 64)
	rows, err := list[row](r.Context(), s.DB, `SELECT `+paymentCols+`, pr.title AS project_title, pr.client_id, c.name AS client_name,
		li.invoice_number, li.status AS invoice_status
		FROM payments p JOIN projects pr ON pr.id = p.project_id JOIN clients c ON c.id = pr.client_id
		LEFT JOIN LATERAL (SELECT invoice_number, status FROM invoices WHERE payment_id = p.id ORDER BY id DESC LIMIT 1) li ON true
		WHERE p.user_id = $1 AND `+cond+` AND ($3 = 0 OR p.project_id = $3) AND ($4 = 0 OR pr.client_id = $4)
		ORDER BY p.due_date NULLS LAST, p.id`, uid(r), s.today(), projectID, clientID)
	if err != nil {
		return err
	}
	return writeJSON(w, 200, rows)
}

type paymentInput struct {
	ProjectID                        Opt[int64]
	Label, Status, DueDate, PaidDate Opt[string]
	Amount                           Opt[float64]
}

func (in *paymentInput) validate(create bool) errs {
	e := errs{}
	e.text("label", &in.Label, 255, false, create)
	if create && !in.Amount.Set {
		e["amount"] = "Required"
	}
	e.money("amount", &in.Amount, 0, true)
	e.enum("status", in.Status, "pending", "sent", "paid")
	e.date("dueDate", &in.DueDate, true)
	e.date("paidDate", &in.PaidDate, true)
	return e
}

// paidDate applies the rule: paid without a date gets today; anything else has no paid date.
func (s *Server) paidDate(status string, paid *string) any {
	switch {
	case status != "paid":
		return nil
	case paid == nil || *paid == "":
		return s.today()
	default:
		return *paid
	}
}

func (s *Server) createPayment(w http.ResponseWriter, r *http.Request) error {
	var in paymentInput
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx, u := r.Context(), uid(r)
	e := in.validate(true)
	if !in.ProjectID.has() {
		e["projectId"] = "Required"
	} else if ok, err := owned(ctx, s.DB, "projects", in.ProjectID.V, u); err != nil {
		return err
	} else if !ok {
		e["projectId"] = "Project not found"
	}
	if err := e.err(); err != nil {
		return err
	}
	if in.Label.V == "" {
		in.Label.V = "Payment"
	}
	if in.Status.V == "" {
		in.Status.V = "pending"
	}
	var paid *string
	if in.PaidDate.has() {
		paid = &in.PaidDate.V
	}
	p, err := one[Payment](ctx, s.DB, `INSERT INTO payments AS p (user_id, project_id, label, amount, status, due_date, paid_date)
		VALUES ($1, $3, $4, $5, $6, $7, $8) RETURNING `+paymentCols,
		u, s.today(), in.ProjectID.V, in.Label.V, in.Amount.V, in.Status.V, nullable(in.DueDate), s.paidDate(in.Status.V, paid))
	if err != nil {
		return err
	}
	return writeJSON(w, 201, p)
}

func (s *Server) updatePayment(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in paymentInput
	if err := decode(r, &in); err != nil {
		return err
	}
	if err := in.validate(false).err(); err != nil {
		return err
	}
	ctx, u, today := r.Context(), uid(r), s.today()
	cur, err := one[Payment](ctx, s.DB, "SELECT "+paymentCols+" FROM payments p WHERE p.id = $1 AND p.user_id = $3", id, today, u)
	if err != nil {
		return err
	}
	if in.Label.Set {
		cur.Label = in.Label.V
		if cur.Label == "" {
			cur.Label = "Payment"
		}
	}
	if in.Amount.Set {
		cur.Amount = in.Amount.V
	}
	if in.Status.Set {
		cur.Status = in.Status.V
	}
	if in.DueDate.Set {
		cur.DueDate = nil
		if in.DueDate.has() {
			cur.DueDate = &in.DueDate.V
		}
	}
	if in.PaidDate.Set {
		cur.PaidDate = nil
		if in.PaidDate.has() {
			cur.PaidDate = &in.PaidDate.V
		}
	}
	p, err := one[Payment](ctx, s.DB, `UPDATE payments p SET label = $3, amount = $4, status = $5, due_date = $6, paid_date = $7, updated_at = now()
		WHERE p.id = $1 AND p.user_id = $8 RETURNING `+paymentCols,
		id, today, cur.Label, cur.Amount, cur.Status, cur.DueDate, s.paidDate(cur.Status, cur.PaidDate), u)
	if err != nil {
		return err
	}
	return writeJSON(w, 200, p)
}

func (s *Server) deletePayment(w http.ResponseWriter, r *http.Request) error {
	return s.deleteOwned(w, r, "payments") // billed time entries are unlinked by ON DELETE SET NULL
}

// --- time entries ---

type TimeEntry struct {
	ID          int64     `json:"id"`
	ProjectID   int64     `json:"projectId"`
	Date        string    `json:"date"`
	Hours       float64   `json:"hours"`
	Description string    `json:"description"`
	PaymentID   *int64    `json:"paymentId"`
	CreatedAt   time.Time `json:"createdAt"`
}

const timeEntryCols = "t.id, t.project_id, t.date::text AS date, t.hours::float8 AS hours, t.description, t.payment_id, t.created_at"

type timeEntryInput struct {
	ProjectID         Opt[int64]
	Date, Description Opt[string]
	Hours             Opt[float64]
}

func (in *timeEntryInput) validate(create bool) errs {
	e := errs{}
	if create && !in.Date.Set {
		e["date"] = "Required"
	}
	e.date("date", &in.Date, false)
	if create && !in.Hours.Set {
		e["hours"] = "Required"
	}
	if in.Hours.Set {
		in.Hours.V = round2(in.Hours.V)
		if in.Hours.Null || in.Hours.V <= 0 || in.Hours.V > 24 {
			e["hours"] = "Must be more than 0 and at most 24"
		}
	}
	e.text("description", &in.Description, 1000, false, create)
	return e
}

func (s *Server) createTimeEntry(w http.ResponseWriter, r *http.Request) error {
	var in timeEntryInput
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx, u := r.Context(), uid(r)
	e := in.validate(true)
	if !in.ProjectID.has() {
		e["projectId"] = "Required"
	} else if ok, err := owned(ctx, s.DB, "projects", in.ProjectID.V, u); err != nil {
		return err
	} else if !ok {
		e["projectId"] = "Project not found"
	}
	if err := e.err(); err != nil {
		return err
	}
	t, err := one[TimeEntry](ctx, s.DB, `INSERT INTO time_entries AS t (user_id, project_id, date, hours, description)
		VALUES ($1, $2, $3, $4, $5) RETURNING `+timeEntryCols, u, in.ProjectID.V, in.Date.V, in.Hours.V, in.Description.V)
	if err != nil {
		return err
	}
	return writeJSON(w, 201, t)
}

// unbilledEntry 404s for a missing entry and 422s for a billed one.
func (s *Server) unbilledEntry(r *http.Request) (int64, error) {
	id, err := pathID(r)
	if err != nil {
		return 0, err
	}
	var paymentID *int64
	if err := s.DB.QueryRow(r.Context(), "SELECT payment_id FROM time_entries WHERE id = $1 AND user_id = $2", id, uid(r)).Scan(&paymentID); err != nil {
		return 0, err
	}
	if paymentID != nil {
		return 0, httpErr(422, "This entry is already billed; delete its payment first to change it")
	}
	return id, nil
}

func (s *Server) updateTimeEntry(w http.ResponseWriter, r *http.Request) error {
	id, err := s.unbilledEntry(r)
	if err != nil {
		return err
	}
	var in timeEntryInput
	if err := decode(r, &in); err != nil {
		return err
	}
	if err := in.validate(false).err(); err != nil {
		return err
	}
	c := cols{}
	if in.Date.Set {
		c.set("date", in.Date.V)
	}
	if in.Hours.Set {
		c.set("hours", in.Hours.V)
	}
	if in.Description.Set {
		c.set("description", in.Description.V)
	}
	set, ok := c.update()
	if !ok {
		set = "id = id"
	}
	ph := c.where(id, uid(r))
	t, err := one[TimeEntry](r.Context(), s.DB, "UPDATE time_entries t SET "+set+" WHERE t.id = "+ph[0]+" AND t.user_id = "+ph[1]+
		" AND t.payment_id IS NULL RETURNING "+timeEntryCols, c.args...)
	if err != nil {
		return err
	}
	return writeJSON(w, 200, t)
}

func (s *Server) deleteTimeEntry(w http.ResponseWriter, r *http.Request) error {
	id, err := s.unbilledEntry(r)
	if err != nil {
		return err
	}
	if _, err := s.DB.Exec(r.Context(), "DELETE FROM time_entries WHERE id = $1 AND user_id = $2 AND payment_id IS NULL", id, uid(r)); err != nil {
		return err
	}
	return noContent(w)
}
