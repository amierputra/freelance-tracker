// Package api implements the HTTP API described in docs/API.md.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"mime"
	"net/http"
	netmail "net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amierputra/freelance-tracker/backend/internal/mail"
)

type Server struct {
	DB           *pgxpool.Pool
	Loc          *time.Location // "today" is computed here
	CookieSecure bool
	TrustProxy   bool
	Mail         mail.Sender
	MailMode     string // "smtp" or "log"
	AppURL       string // public base URL used in emails, e.g. https://app.example.com
	limiter      limiter
}

type handlerFunc func(w http.ResponseWriter, r *http.Request) error

// Handler returns the /api router.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	pub := func(p string, h handlerFunc) { mux.Handle(p, s.wrap(h)) }
	priv := func(p string, h handlerFunc) { mux.Handle(p, s.wrap(s.auth(h))) }

	pub("GET /api/health", func(w http.ResponseWriter, r *http.Request) error {
		return writeJSON(w, 200, map[string]bool{"ok": true})
	})
	pub("POST /api/auth/signup", s.signup)
	pub("POST /api/auth/login", s.login)
	priv("POST /api/auth/logout", s.logout)
	priv("GET /api/auth/me", s.me)
	priv("PATCH /api/auth/me", s.updateMe)
	priv("POST /api/auth/password", s.changePassword)

	priv("GET /api/settings", s.getSettings)
	priv("PATCH /api/settings", s.updateSettings)
	priv("GET /api/badges", s.badges)
	priv("GET /api/onboarding", s.onboarding)
	priv("POST /api/onboarding/dismiss", s.dismissOnboarding)
	priv("GET /api/search", s.search)
	priv("GET /api/dashboard", s.dashboard)
	priv("GET /api/reports", s.reports)
	priv("GET /api/export/{file}", s.export)

	priv("GET /api/clients", s.listClients)
	priv("POST /api/clients", s.createClient)
	priv("GET /api/clients/{id}", s.getClient)
	priv("PATCH /api/clients/{id}", s.updateClient)
	priv("DELETE /api/clients/{id}", s.deleteClient)

	priv("GET /api/projects", s.listProjects)
	priv("POST /api/projects", s.createProject)
	priv("GET /api/projects/{id}", s.getProject)
	priv("PATCH /api/projects/{id}", s.updateProject)
	priv("DELETE /api/projects/{id}", s.deleteProject)
	priv("POST /api/projects/{id}/bill-time", s.billTime)

	priv("GET /api/payments", s.listPayments)
	priv("POST /api/payments", s.createPayment)
	priv("PATCH /api/payments/{id}", s.updatePayment)
	priv("DELETE /api/payments/{id}", s.deletePayment)

	priv("POST /api/time-entries", s.createTimeEntry)
	priv("PATCH /api/time-entries/{id}", s.updateTimeEntry)
	priv("DELETE /api/time-entries/{id}", s.deleteTimeEntry)

	priv("GET /api/invoices", s.listInvoices)
	priv("POST /api/invoices", s.createInvoice)
	priv("GET /api/invoices/{id}", s.getInvoice)
	priv("PATCH /api/invoices/{id}", s.updateInvoice)
	priv("DELETE /api/invoices/{id}", s.deleteInvoice)
	priv("GET /api/invoices/{id}/pdf", s.invoicePDF)
	priv("POST /api/invoices/{id}/send", s.sendInvoice)
	priv("POST /api/invoices/{id}/public-link/reset", s.resetPublicLink)

	priv("GET /api/settings/duitnow-qr", s.getDuitNowQR)
	priv("PUT /api/settings/duitnow-qr", s.putDuitNowQR)
	priv("DELETE /api/settings/duitnow-qr", s.deleteDuitNowQR)

	pub("GET /api/public/invoices/{token}", s.publicInvoice)
	pub("GET /api/public/invoices/{token}/pdf", s.publicInvoicePDF)
	pub("GET /api/public/invoices/{token}/duitnow-qr", s.publicDuitNowQR)

	pub("/api/", func(w http.ResponseWriter, r *http.Request) error { return errNotFound })
	return jsonOnly(mux)
}

// SecurityHeaders sets browser hardening headers on every response. HSTS only when hsts is true (server is behind HTTPS).
// The CSP matches the built SPA: bundled fonts/scripts, inline styles from component libraries, data: images.
// X-Frame-Options is SAMEORIGIN, not DENY, because the invoice page previews the PDF in a same-origin iframe.
func SecurityHeaders(next http.Handler, hsts bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; img-src 'self' data: blob:; font-src 'self' data: https://fonts.gstatic.com; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'")
		if hsts {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// throttle counts one hit against key in the shared limiter and returns 429 once maxFails hits land inside failWindow.
func (s *Server) throttle(key string) error {
	if s.limiter.blocked(key) {
		return httpErr(429, "Too many requests. Try again in a few minutes.")
	}
	s.limiter.fail(key)
	return nil
}

// jsonOnly caps request bodies at 1 MB and rejects bodies that aren't JSON.
func jsonOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength != 0 && r.Body != nil && r.Body != http.NoBody {
			if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
				writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type must be application/json"}) //nolint:errcheck
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		next.ServeHTTP(w, r)
	})
}

// --- errors ---

type apiError struct {
	Status int               `json:"-"`
	Msg    string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

func (e *apiError) Error() string { return e.Msg }

func httpErr(status int, msg string) error { return &apiError{Status: status, Msg: msg} }

func fieldErr(key, msg string) error {
	return &apiError{Status: 422, Msg: msg, Fields: map[string]string{key: msg}}
}

var errNotFound = httpErr(404, "Not found")

func (s *Server) wrap(h handlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)
		if err == nil {
			return
		}
		var ae *apiError
		var mbe *http.MaxBytesError
		switch {
		case errors.As(err, &ae):
		case errors.Is(err, pgx.ErrNoRows):
			ae = errNotFound.(*apiError)
		case errors.As(err, &mbe):
			ae = &apiError{Status: 413, Msg: "Request body too large"}
		default:
			slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
			ae = &apiError{Status: 500, Msg: "Internal server error"}
		}
		writeJSON(w, ae.Status, ae) //nolint:errcheck
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

func noContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func decode(r *http.Request, v any) error {
	err := json.NewDecoder(r.Body).Decode(v)
	var te *json.UnmarshalTypeError
	var mbe *http.MaxBytesError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &mbe):
		return err
	case errors.As(err, &te) && te.Field != "":
		return fieldErr(te.Field, "Invalid value")
	default:
		return httpErr(400, "Invalid JSON body")
	}
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errNotFound
	}
	return id, nil
}

func isUniqueViolation(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

func (s *Server) today() string { return time.Now().In(s.Loc).Format(time.DateOnly) }

// --- queries ---

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// list scans rows into T by column name (snake_case columns match CamelCase fields).
func list[T any](ctx context.Context, q querier, sql string, args ...any) ([]T, error) {
	rows, _ := q.Query(ctx, sql, args...)
	out, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if out == nil {
		out = []T{}
	}
	return out, err
}

func one[T any](ctx context.Context, q querier, sql string, args ...any) (T, error) {
	rows, _ := q.Query(ctx, sql, args...)
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])
}

// owned reports whether id exists in table for the user; table is always a constant.
func owned(ctx context.Context, q querier, table string, id, uid int64) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM "+table+" WHERE id = $1 AND user_id = $2)", id, uid).Scan(&ok)
	return ok, err
}

func (s *Server) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.DB, fn)
}

// cols collects column assignments for INSERT/UPDATE built from present fields.
type cols struct {
	names []string
	args  []any
}

func (c *cols) set(name string, v any) {
	c.names = append(c.names, name)
	c.args = append(c.args, v)
}

func (c *cols) insert(table string) string {
	ph := make([]string, len(c.names))
	for i := range ph {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	return fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, strings.Join(c.names, ", "), strings.Join(ph, ", "))
}

// update returns "a = $1, b = $2"; ok is false when nothing is set.
func (c *cols) update() (sql string, ok bool) {
	parts := make([]string, len(c.names))
	for i, n := range c.names {
		parts[i] = fmt.Sprintf("%s = $%d", n, i+1)
	}
	return strings.Join(parts, ", "), len(parts) > 0
}

// where appends args and returns their placeholders, e.g. "$3", "$4".
func (c *cols) where(args ...any) []string {
	ph := make([]string, len(args))
	for i, a := range args {
		c.args = append(c.args, a)
		ph[i] = fmt.Sprintf("$%d", len(c.args))
	}
	return ph
}

// --- input & validation ---

// Opt is a JSON field that remembers whether it was present and whether it was null.
type Opt[T any] struct {
	Set, Null bool
	V         T
}

func (o *Opt[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if string(b) == "null" {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.V)
}

func (o Opt[T]) has() bool { return o.Set && !o.Null }

type errs map[string]string

func (e errs) err() error {
	if len(e) == 0 {
		return nil
	}
	return &apiError{Status: 422, Msg: "Please check the highlighted fields", Fields: e}
}

// text trims and bounds a string field; null means "". required applies when
// creating (must be present) and whenever present (must not be blank).
func (e errs) text(key string, o *Opt[string], max int, required, create bool) {
	o.V = strings.TrimSpace(o.V)
	switch {
	case required && ((create && !o.Set) || (o.Set && o.V == "")):
		e[key] = "Required"
	case utf8.RuneCountInString(o.V) > max:
		e[key] = fmt.Sprintf("Must be at most %d characters", max)
	}
}

func (e errs) email(key string, o *Opt[string], required, create bool) {
	e.text(key, o, 254, required, create)
	if _, bad := e[key]; bad || o.V == "" {
		return
	}
	if a, err := netmail.ParseAddress(o.V); err != nil || a.Address != o.V {
		e[key] = "Invalid email"
	}
	o.V = strings.ToLower(o.V)
}

func (e errs) enum(key string, o Opt[string], allowed ...string) {
	if !o.Set {
		return
	}
	for _, a := range allowed {
		if o.V == a && !o.Null {
			return
		}
	}
	e[key] = "Must be one of " + strings.Join(allowed, ", ")
}

// date validates YYYY-MM-DD; null (or "", as sent by empty date inputs) is allowed only when nullable.
func (e errs) date(key string, o *Opt[string], nullable bool) {
	if !o.Set {
		return
	}
	if o.Null || o.V == "" {
		o.Null = true
		if !nullable {
			e[key] = "Required"
		}
		return
	}
	if !validDate(o.V) {
		e[key] = "Invalid date (YYYY-MM-DD)"
	}
}

func validDate(s string) bool {
	t, err := time.Parse(time.DateOnly, s)
	return err == nil && t.Year() >= 1900 && t.Year() <= 9999
}

// money rounds to cents and bounds to NUMERIC(12,2).
func (e errs) money(key string, o *Opt[float64], min float64, exclusive bool) {
	if !o.Set {
		return
	}
	if o.Null {
		e[key] = "Required"
		return
	}
	o.V = round2(o.V)
	switch {
	case math.IsNaN(o.V) || math.Abs(o.V) >= 1e10:
		e[key] = "Invalid amount"
	case exclusive && o.V <= min:
		e[key] = fmt.Sprintf("Must be greater than %g", min)
	case !exclusive && o.V < min:
		e[key] = fmt.Sprintf("Must be at least %g", min)
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// nullable turns an absent or null optional into SQL NULL.
func nullable(o Opt[string]) any {
	if !o.has() {
		return nil
	}
	return o.V
}
