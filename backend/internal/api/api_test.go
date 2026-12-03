package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amierputra/freelance-tracker/backend/internal/db"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	if dsn := os.Getenv("TEST_DATABASE_URL"); dsn != "" {
		var err error
		if testPool, err = db.Open(context.Background(), dsn); err != nil {
			fmt.Fprintln(os.Stderr, "test db:", err)
			os.Exit(1)
		}
		defer testPool.Close()
	}
	os.Exit(m.Run())
}

type env struct {
	t   *testing.T
	srv *Server
	url string
}

func setup(t *testing.T) *env {
	t.Helper()
	if testPool == nil {
		t.Skip("TEST_DATABASE_URL not set")
	}
	if _, err := testPool.Exec(context.Background(), "TRUNCATE users RESTART IDENTITY CASCADE"); err != nil {
		t.Fatal(err)
	}
	loc, _ := time.LoadLocation("Asia/Kuala_Lumpur")
	s := &Server{DB: testPool, Loc: loc}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return &env{t, s, ts.URL}
}

type client struct {
	t  *testing.T
	hc *http.Client
	e  *env
}

func (e *env) anon() *client {
	jar, _ := cookiejar.New(nil)
	return &client{e.t, &http.Client{Jar: jar}, e}
}

// user signs up a fresh account and returns a logged-in client.
func (e *env) user(email string) *client {
	c := e.anon()
	c.call("POST", "/api/auth/signup", obj{"name": "Test", "email": email, "password": "password123"}, 201)
	return c
}

type obj = map[string]any

func (c *client) raw(method, path string, body any) (*http.Response, []byte) {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.e.url+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.hc.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, b
}

// call asserts the status and decodes a JSON object response (nil for 204).
func (c *client) call(method, path string, body any, want int) obj {
	c.t.Helper()
	res, b := c.raw(method, path, body)
	if res.StatusCode != want {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.StatusCode, want, b)
	}
	if len(b) == 0 || b[0] != '{' {
		return nil
	}
	var out obj
	if err := json.Unmarshal(b, &out); err != nil {
		c.t.Fatal(err)
	}
	return out
}

func (c *client) list(path string) []any {
	c.t.Helper()
	res, b := c.raw("GET", path, nil)
	if res.StatusCode != 200 {
		c.t.Fatalf("GET %s: %d %s", path, res.StatusCode, b)
	}
	var out []any
	if err := json.Unmarshal(b, &out); err != nil {
		c.t.Fatal(err)
	}
	return out
}

func id(o obj) string { return fmt.Sprint(o["id"]) }

func eq(t *testing.T, what string, got, want any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func (e *env) day(offset int) string {
	return time.Now().In(e.srv.Loc).AddDate(0, 0, offset).Format(time.DateOnly)
}

// fixture creates a client, a fixed project with a payment and an hourly project with a time entry.
type fixture struct{ client, project, payment, hourly, entry obj }

func (c *client) fixture() fixture {
	var f fixture
	f.client = c.call("POST", "/api/clients", obj{"name": "Acme Sdn Bhd", "email": "ap@acme.my"}, 201)
	f.project = c.call("POST", "/api/projects", obj{"clientId": f.client["id"], "title": "Website", "amount": 5000,
		"payments": []obj{{"label": "Deposit", "amount": 1500}}}, 201)
	f.payment = c.list("/api/payments?projectId=" + id(f.project))[0].(obj)
	f.hourly = c.call("POST", "/api/projects", obj{"clientId": f.client["id"], "title": "Retainer", "pricingType": "hourly", "amount": 100}, 201)
	f.entry = c.call("POST", "/api/time-entries", obj{"projectId": f.hourly["id"], "date": "2026-01-05", "hours": 2}, 201)
	return f
}

func TestAuth(t *testing.T) {
	e := setup(t)
	anon := e.anon()
	anon.call("GET", "/api/health", nil, 200)
	anon.call("GET", "/api/auth/me", nil, 401)
	anon.call("GET", "/api/clients", nil, 401)

	a := e.user("Ali@Example.com")
	me := a.call("GET", "/api/auth/me", nil, 200)
	eq(t, "email lowercased", me["email"], "ali@example.com")
	e.anon().call("POST", "/api/auth/signup", obj{"name": "X", "email": "ali@example.com", "password": "password123"}, 409)
	res := e.anon().call("POST", "/api/auth/signup", obj{"name": "", "email": "bad", "password": "short"}, 422)
	fields := res["fields"].(obj)
	for _, k := range []string{"name", "email", "password"} {
		if fields[k] == nil {
			t.Errorf("missing field error %s", k)
		}
	}
	eq(t, "settings created", a.call("GET", "/api/settings", nil, 200)["paymentTermsDays"], 14)

	// 415 for non-JSON bodies.
	req, _ := http.NewRequest("POST", e.url+"/api/auth/login", strings.NewReader("email=x"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r415, _ := http.DefaultClient.Do(req)
	eq(t, "form body status", r415.StatusCode, 415)

	e.anon().call("POST", "/api/auth/login", obj{"email": "ali@example.com", "password": "wrong-pass"}, 401)
	e.anon().call("POST", "/api/auth/login", obj{"email": "nobody@example.com", "password": "password123"}, 401)
	b := e.anon()
	b.call("POST", "/api/auth/login", obj{"email": "ALI@example.com", "password": "password123"}, 200)

	upd := a.call("PATCH", "/api/auth/me", obj{"name": "Ali Bin Abu"}, 200)
	eq(t, "name", upd["name"], "Ali Bin Abu")
	e.user("taken@example.com")
	a.call("PATCH", "/api/auth/me", obj{"email": "taken@example.com"}, 409)

	a.call("POST", "/api/auth/password", obj{"currentPassword": "nope", "newPassword": "newpassword1"}, 422)
	a.call("POST", "/api/auth/password", obj{"currentPassword": "password123", "newPassword": "newpassword1"}, 204)
	a.call("GET", "/api/auth/me", nil, 200)
	b.call("GET", "/api/auth/me", nil, 401) // other session revoked
	e.anon().call("POST", "/api/auth/login", obj{"email": "ali@example.com", "password": "newpassword1"}, 200)

	// Wrong current passwords hit the shared failure limiter.
	e.srv.limiter = limiter{} // forget the failures above
	for range maxFails {
		a.call("POST", "/api/auth/password", obj{"currentPassword": "nope", "newPassword": "newpassword2"}, 422)
	}
	a.call("POST", "/api/auth/password", obj{"currentPassword": "newpassword1", "newPassword": "newpassword2"}, 429)

	a.call("POST", "/api/auth/logout", nil, 204)
	a.call("GET", "/api/auth/me", nil, 401)
}

func TestLoginRateLimit(t *testing.T) {
	e := setup(t)
	e.user("ali@example.com")
	c := e.anon()
	for range maxFails {
		c.call("POST", "/api/auth/login", obj{"email": "ali@example.com", "password": "wrong-pass"}, 401)
	}
	c.call("POST", "/api/auth/login", obj{"email": "ali@example.com", "password": "password123"}, 429)
}

func TestTenantIsolation(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": f.payment["id"]}, 201)
	b := e.user("b@example.com")
	bClient := b.call("POST", "/api/clients", obj{"name": "Mine"}, 201)
	bProject := b.call("POST", "/api/projects", obj{"clientId": bClient["id"], "title": "Mine"}, 201)

	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{"GET", "/api/clients/" + id(f.client), nil},
		{"PATCH", "/api/clients/" + id(f.client), obj{"name": "x"}},
		{"DELETE", "/api/clients/" + id(f.client), nil},
		{"GET", "/api/projects/" + id(f.project), nil},
		{"PATCH", "/api/projects/" + id(f.project), obj{"title": "x"}},
		{"DELETE", "/api/projects/" + id(f.project), nil},
		{"POST", "/api/projects/" + id(f.hourly) + "/bill-time", nil},
		{"PATCH", "/api/payments/" + id(f.payment), obj{"label": "x"}},
		{"DELETE", "/api/payments/" + id(f.payment), nil},
		{"PATCH", "/api/time-entries/" + id(f.entry), obj{"hours": 1}},
		{"DELETE", "/api/time-entries/" + id(f.entry), nil},
		{"GET", "/api/invoices/" + id(inv), nil},
		{"PATCH", "/api/invoices/" + id(inv), obj{"status": "sent"}},
		{"DELETE", "/api/invoices/" + id(inv), nil},
		{"GET", "/api/invoices/" + id(inv) + "/pdf", nil},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) { b.call(tc.method, tc.path, tc.body, 404) })
	}

	for _, tc := range []struct {
		path, field string
		body        obj
	}{
		{"/api/projects", "clientId", obj{"clientId": f.client["id"], "title": "x"}},
		{"/api/payments", "projectId", obj{"projectId": f.project["id"], "amount": 10}},
		{"/api/time-entries", "projectId", obj{"projectId": f.hourly["id"], "date": "2026-01-01", "hours": 1}},
		{"/api/invoices", "projectId", obj{"projectId": f.project["id"], "lineItems": []obj{{"description": "x", "amount": 1}}}},
		{"/api/invoices", "paymentId", obj{"projectId": bProject["id"], "paymentId": f.payment["id"]}},
	} {
		t.Run("POST "+tc.path+" "+tc.field, func(t *testing.T) {
			res := b.call("POST", tc.path, tc.body, 422)
			if res["fields"].(obj)[tc.field] == nil {
				t.Errorf("no fields.%s in %v", tc.field, res)
			}
		})
	}

	// B's lists never show A's rows, and A's data survived.
	for _, p := range []string{"/api/clients", "/api/projects", "/api/payments?filter=all", "/api/invoices"} {
		for _, row := range b.list(p) {
			if p == "/api/clients" && id(row.(obj)) == id(f.client) {
				t.Errorf("%s leaks A's rows", p)
			}
		}
	}
	eq(t, "B sees own clients only", len(b.list("/api/clients")), 1)
	eq(t, "B search", len(b.call("GET", "/api/search?q=acme", nil, 200)["clients"].([]any)), 0)
	a.call("GET", "/api/invoices/"+id(inv), nil, 200)
	eq(t, "A still has projects", len(a.list("/api/projects")), 2)
}

func TestInvoiceCreation(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	a.call("PATCH", "/api/settings", obj{"businessName": "Ali Studio", "bankName": "Maybank", "invoiceNotes": "Thanks!"}, 200)
	f := a.fixture()

	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": f.payment["id"]}, 201)
	eq(t, "number", inv["invoiceNumber"], "INV-0001")
	eq(t, "issueDate", inv["issueDate"], e.day(0))
	eq(t, "dueDate", inv["dueDate"], e.day(14))
	eq(t, "notes", inv["notes"], "Thanks!")
	eq(t, "status", inv["status"], "draft")
	eq(t, "total", inv["total"], 1500)
	eq(t, "clientId", inv["clientId"], f.client["id"])
	eq(t, "line", inv["lineItems"].([]any)[0].(obj)["description"], "Website - Deposit")
	eq(t, "billFrom", inv["billFrom"].(obj)["name"], "Ali Studio")
	eq(t, "billFrom bank", inv["billFrom"].(obj)["bankName"], "Maybank")
	eq(t, "billTo", inv["billTo"].(obj)["email"], "ap@acme.my")
	eq(t, "payment invoiceId", a.list("/api/payments?projectId=" + id(f.project))[0].(obj)["invoiceId"], inv["id"])

	// Snapshots don't follow later settings changes.
	a.call("PATCH", "/api/settings", obj{"businessName": "Renamed"}, 200)
	eq(t, "snapshot", a.call("GET", "/api/invoices/"+id(inv), nil, 200)["billFrom"].(obj)["name"], "Ali Studio")

	inv2 := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "issueDate": "2026-02-01", "dueDate": nil,
		"lineItems": []obj{{"description": "Design", "amount": 1000}, {"description": "Discount", "amount": -100}}}, 201)
	eq(t, "number 2", inv2["invoiceNumber"], "INV-0002")
	eq(t, "total 2", inv2["total"], 900)
	eq(t, "due from issue", inv2["dueDate"], "2026-02-15")

	a.call("PATCH", "/api/settings", obj{"nextInvoiceNumber": 2}, 200)
	res := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "lineItems": []obj{{"description": "x", "amount": 1}}}, 409)
	eq(t, "409 message", res["error"], "Invoice number INV-0002 already exists; raise the next number in settings")
	eq(t, "counter not consumed", a.call("GET", "/api/settings", nil, 200)["nextInvoiceNumber"], 2)

	a.call("POST", "/api/invoices", obj{"projectId": f.project["id"]}, 422)
	a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "lineItems": []obj{{"description": "x", "amount": -5}}}, 422)
	a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "lineItems": []obj{}}, 422)
	big := []obj{{"description": "a", "amount": 9e9}, {"description": "b", "amount": 9e9}}
	a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "lineItems": big}, 422) // total overflows NUMERIC(12,2)

	upd := a.call("PATCH", "/api/invoices/"+id(inv2), obj{"lineItems": []obj{{"description": "Design", "amount": 1234.5}}}, 200)
	eq(t, "recomputed", upd["subtotal"], 1234.5)
	eq(t, "list filter", len(a.list("/api/invoices?q=0002")), 1)
	a.call("GET", "/api/invoices?status=bogus", nil, 422)
	a.call("DELETE", "/api/invoices/"+id(inv2), nil, 204)
	a.call("GET", "/api/invoices/"+id(inv2), nil, 404)
}

func TestInvoicePaymentSync(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": f.payment["id"]}, 201)
	payment := func() obj { return a.list("/api/payments?filter=all&projectId=" + id(f.project))[0].(obj) }

	a.call("PATCH", "/api/invoices/"+id(inv), obj{"status": "sent"}, 200)
	eq(t, "sent synced", payment()["status"], "sent")
	eq(t, "invoiceStatus", payment()["invoiceStatus"], "sent")
	a.call("PATCH", "/api/invoices/"+id(inv), obj{"status": "paid"}, 200)
	eq(t, "paid synced", payment()["status"], "paid")
	eq(t, "paidDate", payment()["paidDate"], e.day(0))
	a.call("PATCH", "/api/invoices/"+id(inv), obj{"status": "draft"}, 200)
	eq(t, "no backward sync", payment()["status"], "paid")

	// Paying the payment directly leaves the invoice alone.
	inv2 := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "lineItems": []obj{{"description": "x", "amount": 1}}}, 201)
	p2 := a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 10}, 201)
	inv3 := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": p2["id"]}, 201)
	a.call("PATCH", "/api/payments/"+id(p2), obj{"status": "paid"}, 200)
	eq(t, "invoice untouched", a.call("GET", "/api/invoices/"+id(inv3), nil, 200)["status"], "draft")
	_ = inv2
}

func TestBillTime(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	a.call("POST", "/api/projects/"+id(f.project)+"/bill-time", nil, 422) // fixed project

	pr := a.call("POST", "/api/projects", obj{"clientId": f.client["id"], "title": "Hourly", "pricingType": "hourly", "amount": 10.02}, 201)
	a.call("POST", "/api/projects/"+id(pr)+"/bill-time", nil, 422) // nothing to bill
	entry := a.call("POST", "/api/time-entries", obj{"projectId": pr["id"], "date": "2026-03-01", "hours": 0.25, "description": "Call"}, 201)
	a.call("POST", "/api/time-entries", obj{"projectId": pr["id"], "date": "2026-03-01", "hours": 25}, 422)

	detail := a.call("GET", "/api/projects/"+id(pr), nil, 200)
	eq(t, "unbilledAmount", detail["totals"].(obj)["unbilledAmount"], 2.51)

	pay := a.call("POST", "/api/projects/"+id(pr)+"/bill-time", obj{"dueDate": "2026-04-01"}, 201)
	eq(t, "amount rounds half up", pay["amount"], 2.51)
	eq(t, "label", pay["label"], "Time: 0.25 h")
	eq(t, "status", pay["status"], "pending")
	eq(t, "dueDate", pay["dueDate"], "2026-04-01")

	detail = a.call("GET", "/api/projects/"+id(pr), nil, 200)
	eq(t, "entry linked", detail["timeEntries"].([]any)[0].(obj)["paymentId"], pay["id"])
	eq(t, "unbilledHours", detail["totals"].(obj)["unbilledHours"], 0)
	a.call("POST", "/api/projects/"+id(pr)+"/bill-time", nil, 422)
	a.call("PATCH", "/api/time-entries/"+id(entry), obj{"hours": 1}, 422)
	a.call("DELETE", "/api/time-entries/"+id(entry), nil, 422)

	a.call("DELETE", "/api/payments/"+id(pay), nil, 204)
	detail = a.call("GET", "/api/projects/"+id(pr), nil, 200)
	eq(t, "unbilled again", detail["timeEntries"].([]any)[0].(obj)["paymentId"], nil)
	a.call("PATCH", "/api/time-entries/"+id(entry), obj{"hours": 1.5}, 200)
	pay = a.call("POST", "/api/projects/"+id(pr)+"/bill-time", obj{"label": "March"}, 201)
	eq(t, "custom label", pay["label"], "March")
	eq(t, "amount", pay["amount"], 15.03)
}

func TestPaymentRules(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	p := a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 100, "status": "paid"}, 201)
	eq(t, "paid defaults to today", p["paidDate"], e.day(0))
	eq(t, "label default", p["label"], "Payment")
	p = a.call("PATCH", "/api/payments/"+id(p), obj{"status": "pending"}, 200)
	eq(t, "leaving paid clears", p["paidDate"], nil)
	p = a.call("PATCH", "/api/payments/"+id(p), obj{"status": "paid", "paidDate": "2026-01-15"}, 200)
	eq(t, "explicit paidDate", p["paidDate"], "2026-01-15")
	p = a.call("PATCH", "/api/payments/"+id(p), obj{"label": "Final"}, 200)
	eq(t, "paidDate kept", p["paidDate"], "2026-01-15")

	a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 0}, 422)
	a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 10, "status": "overdue"}, 422)
	a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 10, "dueDate": "2026-13-01"}, 422)

	// Overdue is derived, never stored.
	late := a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 200, "status": "sent", "dueDate": e.day(-1)}, 201)
	eq(t, "overdue", late["overdue"], true)
	eq(t, "due today not overdue", a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 1, "dueDate": e.day(0)}, 201)["overdue"], false)
	eq(t, "overdue filter", len(a.list("/api/payments?filter=overdue")), 1)
	eq(t, "paid filter", len(a.list("/api/payments?filter=paid")), 1)
	badges := a.call("GET", "/api/badges", nil, 200)
	eq(t, "badge count", badges["overdueCount"], 1)
	eq(t, "badge total", badges["overdueTotal"], 200)
	eq(t, "badge today", badges["today"], e.day(0))

	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "dueDate": e.day(-1),
		"lineItems": []obj{{"description": "x", "amount": 5}}}, 201)
	eq(t, "draft never overdue", inv["overdue"], false)
	inv = a.call("PATCH", "/api/invoices/"+id(inv), obj{"status": "sent"}, 200)
	eq(t, "sent invoice overdue", inv["overdue"], true)
	eq(t, "invoice overdue filter", len(a.list("/api/invoices?status=overdue")), 1)

	cl := a.list("/api/clients")[0].(obj)
	eq(t, "client overdue", cl["overdue"], 200)
	eq(t, "client paid", cl["paid"], 100)
}

func TestDashboardAndReports(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	a.call("PATCH", "/api/projects/"+id(f.project), obj{"status": "in_progress", "deadline": e.day(-2)}, 200)
	a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 300, "status": "paid", "paidDate": e.day(0)}, 201)
	a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 50, "dueDate": e.day(3)}, 201)
	a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "lineItems": []obj{{"description": "x", "amount": 700}}}, 201)

	d := a.call("GET", "/api/dashboard", nil, 200)
	for _, k := range []string{"today", "outstandingBalance", "overdueTotal", "collectedThisMonth", "unbilledHours", "activeProjects",
		"overduePayments", "readyToInvoice", "dueThisWeek", "lateProjects", "deadlinesThisWeek", "collected"} {
		if _, ok := d[k]; !ok {
			t.Errorf("dashboard missing %s", k)
		}
	}
	eq(t, "outstanding", d["outstandingBalance"], 1550)
	eq(t, "collectedThisMonth", d["collectedThisMonth"], 300)
	eq(t, "unbilledHours", d["unbilledHours"], 2)
	eq(t, "late", len(d["lateProjects"].([]any)), 1)
	eq(t, "ready", len(d["readyToInvoice"].([]any)), 2)
	eq(t, "dueThisWeek excludes ready", len(d["dueThisWeek"].([]any)), 0)
	coll := d["collected"].([]any)
	eq(t, "collected months", len(coll), 6)
	eq(t, "current month last", coll[5].(obj)["month"], e.day(0)[:7])
	eq(t, "current month total", coll[5].(obj)["total"], 300)
	eq(t, "zero filled", coll[0].(obj)["total"], 0)

	r := a.call("GET", "/api/reports", nil, 200)
	eq(t, "months", len(r["months"].([]any)), 12)
	tot := r["totals"].(obj)
	eq(t, "collected", tot["collected"], 300)
	eq(t, "invoiced", tot["invoiced"], 700)
	eq(t, "outstanding", tot["outstanding"], 1550)
	eq(t, "byClient", r["byClient"].([]any)[0].(obj)["clientName"], "Acme Sdn Bhd")
	eq(t, "years", r["years"], []any{float64(time.Now().In(e.srv.Loc).Year())})
	a.call("GET", "/api/reports?year=abc", nil, 422)

	o := a.call("GET", "/api/onboarding", nil, 200)
	eq(t, "onboarding steps", len(o["steps"].([]any)), 5)
	eq(t, "allDone (no business name)", o["allDone"], false)
	a.call("POST", "/api/onboarding/dismiss", obj{"dismissed": true}, 204)
	eq(t, "dismissed", a.call("GET", "/api/onboarding", nil, 200)["dismissed"], true)

	s := a.call("GET", "/api/search?q=web", nil, 200)
	eq(t, "search projects", len(s["projects"].([]any)), 1)
	eq(t, "empty q", len(a.call("GET", "/api/search?q=", nil, 200)["clients"].([]any)), 0)

	// A paid date in a later month doesn't count as collected this month.
	now := time.Now().In(e.srv.Loc)
	nextMonth := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	a.call("POST", "/api/payments", obj{"projectId": f.project["id"], "amount": 40, "status": "paid", "paidDate": nextMonth}, 201)
	eq(t, "collectedThisMonth ignores later months", a.call("GET", "/api/dashboard", nil, 200)["collectedThisMonth"], 300)

	cd := a.call("GET", "/api/clients/"+id(f.client), nil, 200)
	eq(t, "client detail projects", len(cd["projects"].([]any)), 2)
	eq(t, "client detail invoices", len(cd["invoices"].([]any)), 1)
}

func TestExportAndPDF(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	a.call("PATCH", "/api/clients/"+id(f.client), obj{"notes": "=HYPERLINK(\"x\")"}, 200)
	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": f.payment["id"]}, 201)

	for file, header := range map[string]string{
		"clients":  "ID,Name,Company,Email,Phone,Status,Notes,Created",
		"projects": "ID,Client,Title,Status,Pricing,Amount,Start date,Deadline,Description",
		"payments": "ID,Client,Project,Label,Amount,Status,Due date,Paid date",
		"invoices": "ID,Number,Client,Project,Issue date,Due date,Status,Currency,Total",
	} {
		res, b := a.raw("GET", "/api/export/"+file+".csv", nil)
		eq(t, file+" status", res.StatusCode, 200)
		eq(t, file+" type", res.Header.Get("Content-Type"), "text/csv; charset=utf-8")
		eq(t, file+" header", strings.SplitN(string(b), "\n", 2)[0], header)
		if file == "clients" && !strings.Contains(string(b), `'=HYPERLINK`) {
			t.Errorf("formula not defused: %s", b)
		}
	}
	a.call("GET", "/api/export/users.csv", nil, 404)

	res, b := a.raw("GET", "/api/invoices/"+id(inv)+"/pdf?download=1", nil)
	eq(t, "pdf status", res.StatusCode, 200)
	eq(t, "pdf type", res.Header.Get("Content-Type"), "application/pdf")
	eq(t, "disposition", res.Header.Get("Content-Disposition"), `attachment; filename="INV-0001.pdf"`)
	if !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Errorf("not a PDF: %q", b[:min(20, len(b))])
	}
}

func TestMoneyHelpers(t *testing.T) {
	eq(t, "timeAmount", timeAmount(12.5, 85.5), 1068.75)
	eq(t, "timeAmount half up", timeAmount(1.33, 33.33), 44.33)
	eq(t, "csvSafe number", csvSafe("-12.50"), "-12.50")
	eq(t, "csvSafe formula", csvSafe("+cmd"), "'+cmd")
}
