package api

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (s *Server) reports(w http.ResponseWriter, r *http.Request) error {
	ctx, u := r.Context(), uid(r)
	current := time.Now().In(s.Loc).Year()
	year := current
	if y := r.URL.Query().Get("year"); y != "" {
		var err error
		if year, err = strconv.Atoi(y); err != nil || year < 1900 || year > 9999 {
			return fieldErr("year", "Invalid year")
		}
	}
	type month struct {
		Month     string  `json:"month"`
		Collected float64 `json:"collected"`
		Invoiced  float64 `json:"invoiced"`
	}
	type byClient struct {
		ClientID    int64   `json:"clientId"`
		ClientName  string  `json:"clientName"`
		Collected   float64 `json:"collected"`
		Outstanding float64 `json:"outstanding"`
	}
	var out struct {
		Year     int        `json:"year"`
		Years    []int      `json:"years"`
		Months   []month    `json:"months"`
		ByClient []byClient `json:"byClient"`
		Totals   struct {
			Collected   float64 `json:"collected"`
			Invoiced    float64 `json:"invoiced"`
			Outstanding float64 `json:"outstanding"`
		} `json:"totals"`
	}
	out.Year = year
	start := fmt.Sprintf("%04d-01-01", year)

	rows, _ := s.DB.Query(ctx, `SELECT DISTINCT y::int FROM (
		SELECT extract(year FROM paid_date) AS y FROM payments WHERE user_id = $1 AND paid_date IS NOT NULL
		UNION SELECT extract(year FROM issue_date) FROM invoices WHERE user_id = $1
		UNION SELECT $2::int) t ORDER BY 1 DESC`, u, current)
	defer rows.Close()
	var y int
	out.Years = []int{}
	for rows.Next() {
		if err := rows.Scan(&y); err != nil {
			return err
		}
		out.Years = append(out.Years, y)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	var err error
	if out.Months, err = list[month](ctx, s.DB, `SELECT to_char(m, 'YYYY-MM') AS month,
		coalesce((SELECT sum(amount) FROM payments WHERE user_id = $1 AND status = 'paid'
			AND paid_date >= m AND paid_date < m + interval '1 month'), 0)::float8 AS collected,
		coalesce((SELECT sum(total) FROM invoices WHERE user_id = $1
			AND issue_date >= m AND issue_date < m + interval '1 month'), 0)::float8 AS invoiced
		FROM generate_series($2::date, $2::date + interval '11 months', interval '1 month') m ORDER BY m`, u, start); err != nil {
		return err
	}
	for _, m := range out.Months {
		out.Totals.Collected += m.Collected
		out.Totals.Invoiced += m.Invoiced
	}
	out.Totals.Collected, out.Totals.Invoiced = round2(out.Totals.Collected), round2(out.Totals.Invoiced)

	// Outstanding is the current unpaid balance, independent of the selected year.
	if out.ByClient, err = list[byClient](ctx, s.DB, `SELECT c.id AS client_id, c.name AS client_name,
		coalesce(sum(p.amount) FILTER (WHERE p.status = 'paid' AND p.paid_date >= $2::date AND p.paid_date < $2::date + interval '1 year'), 0)::float8 AS collected,
		coalesce(sum(p.amount) FILTER (WHERE p.status <> 'paid'), 0)::float8 AS outstanding
		FROM clients c JOIN projects pr ON pr.client_id = c.id JOIN payments p ON p.project_id = pr.id
		WHERE c.user_id = $1 GROUP BY c.id, c.name
		HAVING sum(p.amount) FILTER (WHERE p.status <> 'paid' OR (p.paid_date >= $2::date AND p.paid_date < $2::date + interval '1 year')) > 0
		ORDER BY collected DESC, outstanding DESC, c.name`, u, start); err != nil {
		return err
	}
	for _, c := range out.ByClient {
		out.Totals.Outstanding += c.Outstanding
	}
	out.Totals.Outstanding = round2(out.Totals.Outstanding)
	return writeJSON(w, 200, out)
}

var exports = map[string]struct {
	header []string
	sql    string
}{
	"clients.csv": {
		[]string{"ID", "Name", "Company", "Email", "Phone", "Status", "Notes", "Created"},
		`SELECT id, name, company, email, phone, status, notes, to_char(created_at, 'YYYY-MM-DD')
		FROM clients WHERE user_id = $1 ORDER BY id`,
	},
	"projects.csv": {
		[]string{"ID", "Client", "Title", "Status", "Pricing", "Amount", "Start date", "Deadline", "Description"},
		`SELECT p.id, c.name, p.title, p.status, p.pricing_type, p.amount::text, coalesce(p.start_date::text, ''),
		coalesce(p.deadline::text, ''), p.description
		FROM projects p JOIN clients c ON c.id = p.client_id WHERE p.user_id = $1 ORDER BY p.id`,
	},
	"payments.csv": {
		[]string{"ID", "Client", "Project", "Label", "Amount", "Status", "Due date", "Paid date"},
		`SELECT p.id, c.name, pr.title, p.label, p.amount::text, p.status, coalesce(p.due_date::text, ''), coalesce(p.paid_date::text, '')
		FROM payments p JOIN projects pr ON pr.id = p.project_id JOIN clients c ON c.id = pr.client_id
		WHERE p.user_id = $1 ORDER BY p.id`,
	},
	"invoices.csv": {
		[]string{"ID", "Number", "Client", "Project", "Issue date", "Due date", "Status", "Currency", "Total"},
		`SELECT i.id, i.invoice_number, c.name, pr.title, i.issue_date::text, coalesce(i.due_date::text, ''),
		i.status, i.currency, i.total::text
		FROM invoices i JOIN clients c ON c.id = i.client_id JOIN projects pr ON pr.id = i.project_id
		WHERE i.user_id = $1 ORDER BY i.id`,
	},
}

func (s *Server) export(w http.ResponseWriter, r *http.Request) error {
	file := r.PathValue("file")
	ex, ok := exports[file]
	if !ok {
		return errNotFound
	}
	rows, err := s.DB.Query(r.Context(), ex.sql, uid(r))
	if err != nil {
		return err
	}
	defer rows.Close()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+file+`"`)
	cw := csv.NewWriter(w)
	cw.Write(ex.header) //nolint:errcheck
	rec := make([]string, len(ex.header))
	for rows.Next() {
		var id int64
		ptrs := []any{&id}
		for i := 1; i < len(rec); i++ {
			ptrs = append(ptrs, &rec[i])
		}
		if err := rows.Scan(ptrs...); err != nil {
			return err
		}
		rec[0] = strconv.FormatInt(id, 10)
		for i := 1; i < len(rec); i++ {
			rec[i] = csvSafe(rec[i])
		}
		cw.Write(rec) //nolint:errcheck
	}
	cw.Flush()
	return rows.Err()
}

// csvSafe defuses spreadsheet formula injection in user-entered text.
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		if _, err := strconv.ParseFloat(v, 64); err != nil {
			return "'" + v
		}
	}
	return v
}
