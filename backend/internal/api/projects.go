package api

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

type Project struct {
	ID          int64     `json:"id"`
	ClientID    int64     `json:"clientId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	PricingType string    `json:"pricingType"`
	Amount      float64   `json:"amount"`
	StartDate   *string   `json:"startDate"`
	Deadline    *string   `json:"deadline"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

const projectCols = `p.id, p.client_id, p.title, p.description, p.status, p.pricing_type, p.amount::float8 AS amount,
	p.start_date::text AS start_date, p.deadline::text AS deadline, p.created_at, p.updated_at`

type ProjectMoney struct {
	Project
	Owed    float64 `json:"owed"`
	Overdue float64 `json:"overdue"`
}

var projectStatuses = []string{"lead", "in_progress", "review", "completed", "cancelled"}

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) error {
	type row struct {
		Project
		ClientName string `json:"clientName"`
		Money
		HoursLogged float64 `json:"hoursLogged"`
	}
	q := r.URL.Query()
	clientID, _ := strconv.ParseInt(q.Get("clientId"), 10, 64)
	rows, err := list[row](r.Context(), s.DB, `SELECT `+projectCols+`, c.name AS client_name, m.owed, m.overdue, m.paid,
		(SELECT coalesce(sum(hours), 0)::float8 FROM time_entries WHERE project_id = p.id) AS hours_logged
		FROM projects p JOIN clients c ON c.id = p.client_id `+moneyAgg("x.project_id = p.id")+`
		WHERE p.user_id = $1 AND ($3 = '' OR p.status = $3) AND ($4 = 0 OR p.client_id = $4)
		ORDER BY p.created_at DESC, p.id DESC`, uid(r), s.today(), q.Get("status"), clientID)
	if err != nil {
		return err
	}
	return writeJSON(w, 200, rows)
}

func (s *Server) getProject(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	ctx, today, u := r.Context(), s.today(), uid(r)
	var out struct {
		Project
		Client      Client           `json:"client"`
		Payments    []Payment        `json:"payments"`
		TimeEntries []TimeEntry      `json:"timeEntries"`
		Invoices    []InvoiceSummary `json:"invoices"`
		Totals      struct {
			Scheduled      float64 `json:"scheduled"`
			Paid           float64 `json:"paid"`
			Owed           float64 `json:"owed"`
			HoursLogged    float64 `json:"hoursLogged"`
			UnbilledHours  float64 `json:"unbilledHours"`
			UnbilledAmount float64 `json:"unbilledAmount"`
		} `json:"totals"`
	}
	if out.Project, err = one[Project](ctx, s.DB, "SELECT "+projectCols+" FROM projects p WHERE p.id = $1 AND p.user_id = $2", id, u); err != nil {
		return err
	}
	if out.Client, err = one[Client](ctx, s.DB, "SELECT "+clientCols+" FROM clients c WHERE c.id = $1", out.ClientID); err != nil {
		return err
	}
	if out.Payments, err = list[Payment](ctx, s.DB, "SELECT "+paymentCols+" FROM payments p WHERE p.user_id = $1 AND p.project_id = $3 ORDER BY p.due_date NULLS LAST, p.id",
		u, today, id); err != nil {
		return err
	}
	if out.TimeEntries, err = list[TimeEntry](ctx, s.DB, "SELECT "+timeEntryCols+" FROM time_entries t WHERE t.user_id = $1 AND t.project_id = $2 ORDER BY t.date DESC, t.id DESC",
		u, id); err != nil {
		return err
	}
	if out.Invoices, err = list[InvoiceSummary](ctx, s.DB, invoiceSummarySQL+" AND i.project_id = $3 ORDER BY i.issue_date DESC, i.id DESC", u, today, id); err != nil {
		return err
	}
	t := &out.Totals
	for _, p := range out.Payments {
		t.Scheduled += p.Amount
		if p.Status == "paid" {
			t.Paid += p.Amount
		} else {
			t.Owed += p.Amount
		}
	}
	for _, e := range out.TimeEntries {
		t.HoursLogged += e.Hours
		if e.PaymentID == nil {
			t.UnbilledHours += e.Hours
		}
	}
	t.Scheduled, t.Paid, t.Owed = round2(t.Scheduled), round2(t.Paid), round2(t.Owed)
	t.HoursLogged, t.UnbilledHours = round2(t.HoursLogged), round2(t.UnbilledHours)
	if out.PricingType == "hourly" {
		t.UnbilledAmount = timeAmount(t.UnbilledHours, out.Amount)
	}
	return writeJSON(w, 200, out)
}

// timeAmount is round(hours x rate, 2) done in integer cents, so 0.25 h x 10.02 gives 2.51, not 2.50.
func timeAmount(hours, rate float64) float64 {
	h, c := int64(hours*100+0.5), int64(rate*100+0.5) // both are NUMERIC(_,2), non-negative
	return float64((h*c+50)/100) / 100
}

type projectInput struct {
	ClientID                                Opt[int64]
	Title, Description, Status, PricingType Opt[string]
	Amount                                  Opt[float64]
	StartDate, Deadline                     Opt[string]
	Payments                                []struct {
		Label   Opt[string]
		Amount  Opt[float64]
		DueDate Opt[string]
	}
}

func (in *projectInput) validate(create bool) (cols, errs) {
	e := errs{}
	e.text("title", &in.Title, 255, true, create)
	e.text("description", &in.Description, 5000, false, create)
	e.enum("status", in.Status, projectStatuses...)
	e.enum("pricingType", in.PricingType, "fixed", "hourly")
	e.money("amount", &in.Amount, 0, false)
	e.date("startDate", &in.StartDate, true)
	e.date("deadline", &in.Deadline, true)
	c := cols{}
	for i, o := range []Opt[string]{in.Title, in.Description, in.Status, in.PricingType} {
		if o.Set {
			c.set([]string{"title", "description", "status", "pricing_type"}[i], o.V)
		}
	}
	if in.Amount.Set {
		c.set("amount", in.Amount.V)
	}
	if in.StartDate.Set {
		c.set("start_date", nullable(in.StartDate))
	}
	if in.Deadline.Set {
		c.set("deadline", nullable(in.Deadline))
	}
	return c, e
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) error {
	var in projectInput
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx, u := r.Context(), uid(r)
	c, e := in.validate(true)
	for i := range in.Payments {
		p := &in.Payments[i]
		key := fmt.Sprintf("payments.%d.", i)
		e.text(key+"label", &p.Label, 255, false, true)
		if !p.Amount.Set {
			e[key+"amount"] = "Required"
		}
		e.money(key+"amount", &p.Amount, 0, true)
		e.date(key+"dueDate", &p.DueDate, true)
	}
	if !in.ClientID.has() {
		e["clientId"] = "Required"
	} else if ok, err := owned(ctx, s.DB, "clients", in.ClientID.V, u); err != nil {
		return err
	} else if !ok {
		e["clientId"] = "Client not found"
	}
	if err := e.err(); err != nil {
		return err
	}
	if in.PricingType.V == "hourly" && !in.Amount.Set {
		// Hourly projects start at the user's default rate.
		var rate float64
		if err := s.DB.QueryRow(ctx, "SELECT default_hourly_rate::float8 FROM settings WHERE user_id = $1", u).Scan(&rate); err != nil {
			return err
		}
		c.set("amount", rate)
	}
	c.set("client_id", in.ClientID.V)
	c.set("user_id", u)
	var p Project
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		if p, err = one[Project](ctx, tx, c.insert("projects AS p")+" RETURNING "+projectCols, c.args...); err != nil {
			return err
		}
		for _, pay := range in.Payments {
			label := pay.Label.V
			if label == "" {
				label = "Payment"
			}
			if _, err := tx.Exec(ctx, "INSERT INTO payments (user_id, project_id, label, amount, due_date) VALUES ($1, $2, $3, $4, $5)",
				u, p.ID, label, pay.Amount.V, nullable(pay.DueDate)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return writeJSON(w, 201, p)
}

func (s *Server) updateProject(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in projectInput
	if err := decode(r, &in); err != nil {
		return err
	}
	c, e := in.validate(false)
	if err := e.err(); err != nil {
		return err
	}
	set, _ := c.update()
	if set != "" {
		set += ", "
	}
	ph := c.where(id, uid(r))
	p, err := one[Project](r.Context(), s.DB, "UPDATE projects p SET "+set+"updated_at = now() WHERE p.id = "+ph[0]+" AND p.user_id = "+ph[1]+" RETURNING "+projectCols, c.args...)
	if err != nil {
		return err
	}
	return writeJSON(w, 200, p)
}

func (s *Server) deleteProject(w http.ResponseWriter, r *http.Request) error {
	return s.deleteOwned(w, r, "projects")
}

func (s *Server) billTime(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct{ Label, DueDate Opt[string] }
	if r.ContentLength != 0 {
		if err := decode(r, &in); err != nil {
			return err
		}
	}
	e := errs{}
	e.text("label", &in.Label, 255, false, false)
	e.date("dueDate", &in.DueDate, true)
	if err := e.err(); err != nil {
		return err
	}
	ctx, u := r.Context(), uid(r)
	var pay Payment
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		var pricing string
		var rate float64
		// Row lock serialises concurrent bill-time calls for the same project.
		if err := tx.QueryRow(ctx, "SELECT pricing_type, amount::float8 FROM projects WHERE id = $1 AND user_id = $2 FOR UPDATE", id, u).
			Scan(&pricing, &rate); err != nil {
			return err
		}
		if pricing != "hourly" {
			return httpErr(422, "Only hourly projects can bill time")
		}
		var ids []int64
		var hours float64
		rows, _ := tx.Query(ctx, "SELECT id, hours::float8 FROM time_entries WHERE project_id = $1 AND payment_id IS NULL FOR UPDATE", id)
		defer rows.Close()
		for rows.Next() {
			var eid int64
			var h float64
			if err := rows.Scan(&eid, &h); err != nil {
				return err
			}
			ids, hours = append(ids, eid), hours+h
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(ids) == 0 {
			return httpErr(422, "No unbilled time entries")
		}
		hours = round2(hours)
		amount := timeAmount(hours, rate)
		if amount <= 0 {
			return httpErr(422, "Set an hourly rate on the project first")
		}
		label := in.Label.V
		if label == "" {
			label = "Time: " + strconv.FormatFloat(hours, 'f', -1, 64) + " h"
		}
		var err error
		if pay, err = one[Payment](ctx, tx, "INSERT INTO payments AS p (user_id, project_id, label, amount, due_date) VALUES ($1, $3, $4, $5, $6) RETURNING "+paymentCols,
			u, s.today(), id, label, amount, nullable(in.DueDate)); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE time_entries SET payment_id = $1 WHERE id = ANY($2)", pay.ID, ids)
		return err
	})
	if err != nil {
		return err
	}
	return writeJSON(w, 201, pay)
}
