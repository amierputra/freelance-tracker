package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSecurityHeaders(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": f.payment["id"]}, 201)
	ts := httptest.NewServer(SecurityHeaders(e.srv.Handler(), true))
	defer ts.Close()
	e.url = ts.URL

	for _, p := range []string{"/api/health", "/api/public/invoices/" + inv["publicToken"].(string), "/api/public/invoices/short"} {
		res, _ := a.raw("GET", p, nil)
		for k, want := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "SAMEORIGIN",
			"Referrer-Policy": "no-referrer", "Strict-Transport-Security": "max-age=31536000"} {
			eq(t, p+" "+k, res.Header.Get(k), want)
		}
		if !strings.HasPrefix(res.Header.Get("Content-Security-Policy"), "default-src 'self'") {
			t.Errorf("%s: missing CSP", p)
		}
	}
	rec := httptest.NewRecorder()
	SecurityHeaders(http.NotFoundHandler(), false).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	eq(t, "no HSTS over http", rec.Header().Get("Strict-Transport-Security"), "")
}

func TestPublicTokenRateLimit(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": f.payment["id"]}, 201)
	anon := e.anon()
	for range maxFails {
		anon.call("GET", "/api/public/invoices/"+strings.Repeat("0", 64), nil, 404)
	}
	// Misses are refused on every public endpoint; a valid token is still served.
	anon.call("GET", "/api/public/invoices/"+strings.Repeat("0", 64)+"/pdf", nil, 429)
	anon.call("GET", "/api/public/invoices/"+inv["publicToken"].(string), nil, 200)
}

func TestSendRateLimit(t *testing.T) {
	e := setup(t)
	a := e.user("a@example.com")
	f := a.fixture()
	inv := a.call("POST", "/api/invoices", obj{"projectId": f.project["id"], "paymentId": f.payment["id"]}, 201)
	for range maxFails {
		a.call("POST", "/api/invoices/"+id(inv)+"/send", obj{"to": "not-an-email"}, 422)
	}
	a.call("POST", "/api/invoices/"+id(inv)+"/send", obj{"to": "x@y.my"}, 429)
}
