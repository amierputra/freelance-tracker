package api

import (
	"net/http"
	"strings"
	"time"
)

type paymentRow struct {
	ID           int64   `json:"id"`
	Label        string  `json:"label"`
	Amount       float64 `json:"amount"`
	Status       string  `json:"status"`
	DueDate      *string `json:"dueDate"`
	ProjectID    int64   `json:"projectId"`
	ProjectTitle string  `json:"projectTitle"`
	ClientName   string  `json:"clientName"`
}

// paymentRowSQL binds $1 = user; callers append conditions.
const paymentRowSQL = `SELECT p.id, p.label, p.amount::float8 AS amount, p.status, p.due_date::text AS due_date,
	p.project_id, pr.title AS project_title, c.name AS client_name
	FROM payments p JOIN projects pr ON pr.id = p.project_id JOIN clients c ON c.id = pr.client_id
	WHERE p.user_id = $1 AND `

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) error {
	ctx, u := r.Context(), uid(r)
	now := time.Now().In(s.Loc)
	today := now.Format(time.DateOnly)
	weekEnd := now.AddDate(0, 0, 7).Format(time.DateOnly)

	type activeProject struct {
		ID         int64   `json:"id"`
		Title      string  `json:"title"`
		Status     string  `json:"status"`
		Deadline   *string `json:"deadline"`
		ClientName string  `json:"clientName"`
	}
	type month struct {
		Month string  `json:"month"`
		Total float64 `json:"total"`
	}
	var out struct {
		Today              string          `json:"today"`
		OutstandingBalance float64         `json:"outstandingBalance"`
		OverdueTotal       float64         `json:"overdueTotal"`
		CollectedThisMonth float64         `json:"collectedThisMonth"`
		UnbilledHours      float64         `json:"unbilledHours"`
		ActiveProjects     []activeProject `json:"activeProjects"`
		OverduePayments    []paymentRow    `json:"overduePayments"`
		ReadyToInvoice     []paymentRow    `json:"readyToInvoice"`
		DueThisWeek        []paymentRow    `json:"dueThisWeek"`
		LateProjects       []activeProject `json:"lateProjects"`
		DeadlinesThisWeek  []activeProject `json:"deadlinesThisWeek"`
		Collected          []month         `json:"collected"`
	}
	out.Today = today
	monthStart := now.Format("2006-01") + "-01"
	err := s.DB.QueryRow(ctx, `SELECT
		coalesce(sum(amount) FILTER (WHERE status <> 'paid'), 0)::float8,
		coalesce(sum(amount) FILTER (WHERE status <> 'paid' AND due_date < $2::date), 0)::float8,
		coalesce(sum(amount) FILTER (WHERE status = 'paid' AND paid_date >= $3::date AND paid_date < $3::date + interval '1 month'), 0)::float8,
		(SELECT coalesce(sum(hours), 0)::float8 FROM time_entries WHERE user_id = $1 AND payment_id IS NULL)
		FROM payments WHERE user_id = $1`, u, today, monthStart).
		Scan(&out.OutstandingBalance, &out.OverdueTotal, &out.CollectedThisMonth, &out.UnbilledHours)
	if err != nil {
		return err
	}

	if out.ActiveProjects, err = list[activeProject](ctx, s.DB, `SELECT p.id, p.title, p.status, p.deadline::text AS deadline, c.name AS client_name
		FROM projects p JOIN clients c ON c.id = p.client_id
		WHERE p.user_id = $1 AND p.status IN ('lead', 'in_progress', 'review')
		ORDER BY p.deadline NULLS LAST, p.id`, u); err != nil {
		return err
	}
	if out.OverduePayments, err = list[paymentRow](ctx, s.DB, paymentRowSQL+`p.status <> 'paid' AND p.due_date < $2
		ORDER BY p.due_date, p.id`, u, today); err != nil {
		return err
	}
	if out.ReadyToInvoice, err = list[paymentRow](ctx, s.DB, paymentRowSQL+`p.status = 'pending' AND (p.due_date IS NULL OR p.due_date >= $2)
		AND NOT EXISTS (SELECT 1 FROM invoices i WHERE i.payment_id = p.id)
		ORDER BY p.due_date NULLS LAST, p.id LIMIT 5`, u, today); err != nil {
		return err
	}
	due, err := list[paymentRow](ctx, s.DB, paymentRowSQL+`p.status <> 'paid' AND p.due_date BETWEEN $2 AND $3
		ORDER BY p.due_date, p.id`, u, today, weekEnd)
	if err != nil {
		return err
	}
	ready := map[int64]bool{}
	for _, p := range out.ReadyToInvoice {
		ready[p.ID] = true
	}
	out.DueThisWeek = []paymentRow{}
	for _, p := range due {
		if !ready[p.ID] {
			out.DueThisWeek = append(out.DueThisWeek, p)
		}
	}

	out.LateProjects, out.DeadlinesThisWeek = []activeProject{}, []activeProject{}
	for _, p := range out.ActiveProjects {
		if p.Deadline == nil {
			continue
		}
		if p.Status != "lead" && *p.Deadline < today {
			out.LateProjects = append(out.LateProjects, p)
		}
		if *p.Deadline >= today && *p.Deadline <= weekEnd {
			out.DeadlinesThisWeek = append(out.DeadlinesThisWeek, p)
		}
	}

	first := time.Date(now.Year(), now.Month()-5, 1, 0, 0, 0, 0, time.UTC)
	if out.Collected, err = list[month](ctx, s.DB, `SELECT to_char(m, 'YYYY-MM') AS month,
		coalesce((SELECT sum(amount) FROM payments WHERE user_id = $1 AND status = 'paid'
			AND paid_date >= m AND paid_date < m + interval '1 month'), 0)::float8 AS total
		FROM generate_series($2::date, $2::date + interval '5 months', interval '1 month') m ORDER BY m`,
		u, first.Format(time.DateOnly)); err != nil {
		return err
	}
	return writeJSON(w, 200, out)
}

func (s *Server) badges(w http.ResponseWriter, r *http.Request) error {
	today := s.today()
	var out struct {
		Today        string  `json:"today"`
		OverdueCount int     `json:"overdueCount"`
		OverdueTotal float64 `json:"overdueTotal"`
	}
	out.Today = today
	if err := s.DB.QueryRow(r.Context(), `SELECT count(*), coalesce(sum(amount), 0)::float8 FROM payments
		WHERE user_id = $1 AND status <> 'paid' AND due_date < $2::date`, uid(r), today).Scan(&out.OverdueCount, &out.OverdueTotal); err != nil {
		return err
	}
	return writeJSON(w, 200, out)
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) error {
	type projectHit struct {
		Project
		ClientName string `json:"clientName"`
	}
	out := struct {
		Clients  []Client         `json:"clients"`
		Projects []projectHit     `json:"projects"`
		Invoices []InvoiceSummary `json:"invoices"`
	}{[]Client{}, []projectHit{}, []InvoiceSummary{}}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		return writeJSON(w, 200, out)
	}
	ctx, u, like := r.Context(), uid(r), likePattern(q)
	var err error
	if out.Clients, err = list[Client](ctx, s.DB, "SELECT "+clientCols+` FROM clients c
		WHERE c.user_id = $1 AND (c.name ILIKE $2 OR c.company ILIKE $2 OR c.email ILIKE $2)
		ORDER BY c.name LIMIT 5`, u, like); err != nil {
		return err
	}
	if out.Projects, err = list[projectHit](ctx, s.DB, "SELECT "+projectCols+`, c.name AS client_name
		FROM projects p JOIN clients c ON c.id = p.client_id
		WHERE p.user_id = $1 AND p.title ILIKE $2 ORDER BY p.created_at DESC LIMIT 5`, u, like); err != nil {
		return err
	}
	if out.Invoices, err = list[InvoiceSummary](ctx, s.DB, invoiceSummarySQL+` AND (i.invoice_number ILIKE $3 OR c.name ILIKE $3)
		ORDER BY i.issue_date DESC, i.id DESC LIMIT 5`, u, s.today(), like); err != nil {
		return err
	}
	return writeJSON(w, 200, out)
}
