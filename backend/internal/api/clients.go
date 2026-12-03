package api

import (
	"net/http"
	"strings"
	"time"
)

type Client struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Company   string    `json:"company"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Notes     string    `json:"notes"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

const clientCols = "c.id, c.name, c.company, c.email, c.phone, c.notes, c.status, c.created_at, c.updated_at"

type Money struct {
	Owed    float64 `json:"owed"`
	Overdue float64 `json:"overdue"`
	Paid    float64 `json:"paid"`
}

// moneyAgg sums payments matching cond; queries using it bind $2 = today.
func moneyAgg(cond string) string {
	return `LEFT JOIN LATERAL (SELECT
		coalesce(sum(x.amount) FILTER (WHERE x.status <> 'paid'), 0)::float8 AS owed,
		coalesce(sum(x.amount) FILTER (WHERE x.status <> 'paid' AND x.due_date < $2::date), 0)::float8 AS overdue,
		coalesce(sum(x.amount) FILTER (WHERE x.status = 'paid'), 0)::float8 AS paid
		FROM payments x WHERE ` + cond + `) m ON true`
}

const clientMoney = "x.project_id IN (SELECT id FROM projects WHERE client_id = c.id)"

// likePattern escapes LIKE wildcards in user input.
func likePattern(q string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.TrimSpace(q)) + "%"
}

func (s *Server) listClients(w http.ResponseWriter, r *http.Request) error {
	type row struct {
		Client
		Money
		ProjectCount int `json:"projectCount"`
	}
	q := r.URL.Query()
	rows, err := list[row](r.Context(), s.DB, `SELECT `+clientCols+`, m.owed, m.overdue, m.paid,
		(SELECT count(*) FROM projects WHERE client_id = c.id) AS project_count
		FROM clients c `+moneyAgg(clientMoney)+`
		WHERE c.user_id = $1 AND ($3 = '' OR c.status = $3)
		  AND ($4 = '' OR c.name ILIKE $5 OR c.company ILIKE $5 OR c.email ILIKE $5)
		ORDER BY c.created_at DESC, c.id DESC`,
		uid(r), s.today(), q.Get("status"), q.Get("q"), likePattern(q.Get("q")))
	if err != nil {
		return err
	}
	return writeJSON(w, 200, rows)
}

func (s *Server) getClient(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	ctx, today := r.Context(), s.today()
	var out struct {
		Client
		Money
		Projects []ProjectMoney   `json:"projects"`
		Invoices []InvoiceSummary `json:"invoices"`
	}
	type head struct {
		Client
		Money
	}
	h, err := one[head](ctx, s.DB, `SELECT `+clientCols+`, m.owed, m.overdue, m.paid
		FROM clients c `+moneyAgg(clientMoney)+` WHERE c.user_id = $1 AND c.id = $3`, uid(r), today, id)
	if err != nil {
		return err
	}
	out.Client, out.Money = h.Client, h.Money
	if out.Projects, err = list[ProjectMoney](ctx, s.DB, `SELECT `+projectCols+`, m.owed, m.overdue
		FROM projects p `+moneyAgg("x.project_id = p.id")+`
		WHERE p.user_id = $1 AND p.client_id = $3 ORDER BY p.created_at DESC, p.id DESC`, uid(r), today, id); err != nil {
		return err
	}
	if out.Invoices, err = list[InvoiceSummary](ctx, s.DB, invoiceSummarySQL+` AND i.client_id = $3 ORDER BY i.issue_date DESC, i.id DESC`,
		uid(r), today, id); err != nil {
		return err
	}
	return writeJSON(w, 200, out)
}

type clientInput struct {
	Name, Company, Email, Phone, Notes, Status Opt[string]
}

func (in *clientInput) validate(create bool) (cols, error) {
	e := errs{}
	e.text("name", &in.Name, 255, true, create)
	e.text("company", &in.Company, 255, false, create)
	e.email("email", &in.Email, false, create)
	e.text("phone", &in.Phone, 64, false, create)
	e.text("notes", &in.Notes, 5000, false, create)
	e.enum("status", in.Status, "active", "inactive")
	c := cols{}
	for i, o := range []Opt[string]{in.Name, in.Company, in.Email, in.Phone, in.Notes, in.Status} {
		if o.Set {
			c.set([]string{"name", "company", "email", "phone", "notes", "status"}[i], o.V)
		}
	}
	return c, e.err()
}

func (s *Server) createClient(w http.ResponseWriter, r *http.Request) error {
	var in clientInput
	if err := decode(r, &in); err != nil {
		return err
	}
	c, err := in.validate(true)
	if err != nil {
		return err
	}
	c.set("user_id", uid(r))
	cl, err := one[Client](r.Context(), s.DB, c.insert("clients AS c")+" RETURNING "+clientCols, c.args...)
	if err != nil {
		return err
	}
	return writeJSON(w, 201, cl)
}

func (s *Server) updateClient(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in clientInput
	if err := decode(r, &in); err != nil {
		return err
	}
	c, err := in.validate(false)
	if err != nil {
		return err
	}
	set, _ := c.update()
	if set != "" {
		set += ", "
	}
	ph := c.where(id, uid(r))
	cl, err := one[Client](r.Context(), s.DB, "UPDATE clients c SET "+set+"updated_at = now() WHERE c.id = "+ph[0]+" AND c.user_id = "+ph[1]+" RETURNING "+clientCols, c.args...)
	if err != nil {
		return err
	}
	return writeJSON(w, 200, cl)
}

func (s *Server) deleteClient(w http.ResponseWriter, r *http.Request) error {
	return s.deleteOwned(w, r, "clients")
}

// deleteOwned deletes {id} from table (a constant) if the user owns it.
func (s *Server) deleteOwned(w http.ResponseWriter, r *http.Request, table string) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	tag, err := s.DB.Exec(r.Context(), "DELETE FROM "+table+" WHERE id = $1 AND user_id = $2", id, uid(r))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return noContent(w)
}
