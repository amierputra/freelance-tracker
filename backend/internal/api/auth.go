package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	cookieName = "ft_session"
	sessionTTL = 30 * 24 * time.Hour
)

type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

const userCols = "id, email, name, created_at"

type session struct {
	userID    int64
	tokenHash []byte
}

type ctxKey struct{}

func sess(r *http.Request) session { return r.Context().Value(ctxKey{}).(session) }
func uid(r *http.Request) int64    { return sess(r).userID }

func hashToken(t string) []byte {
	h := sha256.Sum256([]byte(t))
	return h[:]
}

// auth resolves the session cookie and slides its expiry (at most one write per day).
func (s *Server) auth(next handlerFunc) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			return httpErr(401, "Not signed in")
		}
		h := hashToken(c.Value)
		var userID int64
		var expires time.Time
		err = s.DB.QueryRow(r.Context(),
			"SELECT user_id, expires_at FROM sessions WHERE token_hash = $1 AND expires_at > now()", h).Scan(&userID, &expires)
		if err == pgx.ErrNoRows {
			s.clearCookie(w)
			return httpErr(401, "Not signed in")
		} else if err != nil {
			return err
		}
		if time.Until(expires) < sessionTTL-24*time.Hour {
			if _, err := s.DB.Exec(r.Context(), "UPDATE sessions SET expires_at = $1 WHERE token_hash = $2", time.Now().Add(sessionTTL), h); err != nil {
				return err
			}
			s.setCookie(w, c.Value)
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, session{userID, h})
		return next(w, r.WithContext(ctx))
	}
}

func (s *Server) startSession(ctx context.Context, w http.ResponseWriter, q querier, userID int64) error {
	b := make([]byte, 32)
	rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)
	if _, err := q.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1 AND expires_at < now()", userID); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)",
		hashToken(token), userID, time.Now().Add(sessionTTL)); err != nil {
		return err
	}
	s.setCookie(w, token)
	return nil
}

func (s *Server) setCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/", MaxAge: int(sessionTTL.Seconds()),
		HttpOnly: true, Secure: s.CookieSecure, SameSite: http.SameSiteLaxMode})
}

func (s *Server) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: s.CookieSecure, SameSite: http.SameSiteLaxMode})
}

// dummyHash keeps login timing the same for unknown emails.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

func validatePassword(e errs, key, pw string) {
	switch {
	case len(pw) < 8:
		e[key] = "Must be at least 8 characters"
	case len(pw) > 72: // bcrypt limit
		e[key] = "Must be at most 72 characters"
	}
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name, Email, BusinessName Opt[string]
		Password                  string
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	e := errs{}
	e.text("name", &in.Name, 100, true, true)
	e.email("email", &in.Email, true, true)
	e.text("businessName", &in.BusinessName, 255, false, true)
	validatePassword(e, "password", in.Password)
	if err := e.err(); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	var u User
	err = s.inTx(r.Context(), func(tx pgx.Tx) error {
		var err error
		u, err = one[User](r.Context(), tx, "INSERT INTO users (email, password_hash, name) VALUES ($1, $2, $3) RETURNING "+userCols,
			in.Email.V, hash, in.Name.V)
		if isUniqueViolation(err) {
			return &apiError{Status: 409, Msg: "An account with this email already exists", Fields: map[string]string{"email": "Already registered"}}
		} else if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), "INSERT INTO settings (user_id, business_name) VALUES ($1, $2)", u.ID, in.BusinessName.V); err != nil {
			return err
		}
		return s.startSession(r.Context(), w, tx, u.ID)
	})
	if err != nil {
		return err
	}
	return writeJSON(w, 201, u)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Email, Password string }
	if err := decode(r, &in); err != nil {
		return err
	}
	ip := s.clientIP(r)
	if s.limiter.blocked(ip) {
		return httpErr(429, "Too many failed attempts. Try again in a few minutes.")
	}
	var u User
	var hash []byte
	err := s.DB.QueryRow(r.Context(), "SELECT "+userCols+", password_hash FROM users WHERE email = $1",
		strings.ToLower(strings.TrimSpace(in.Email))).Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &hash)
	if err == pgx.ErrNoRows {
		hash = dummyHash
	} else if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(in.Password)) != nil || u.ID == 0 {
		s.limiter.fail(ip)
		return httpErr(401, "Invalid email or password")
	}
	if err := s.startSession(r.Context(), w, s.DB, u.ID); err != nil {
		return err
	}
	return writeJSON(w, 200, u)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.DB.Exec(r.Context(), "DELETE FROM sessions WHERE token_hash = $1", sess(r).tokenHash); err != nil {
		return err
	}
	s.clearCookie(w)
	return noContent(w)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	u, err := one[User](r.Context(), s.DB, "SELECT "+userCols+" FROM users WHERE id = $1", uid(r))
	if err != nil {
		return err
	}
	return writeJSON(w, 200, u)
}

func (s *Server) updateMe(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Name, Email Opt[string] }
	if err := decode(r, &in); err != nil {
		return err
	}
	e := errs{}
	e.text("name", &in.Name, 100, true, false)
	e.email("email", &in.Email, true, false)
	if err := e.err(); err != nil {
		return err
	}
	c := cols{}
	if in.Name.Set {
		c.set("name", in.Name.V)
	}
	if in.Email.Set {
		c.set("email", in.Email.V)
	}
	set, ok := c.update()
	if !ok {
		return s.me(w, r)
	}
	u, err := one[User](r.Context(), s.DB, "UPDATE users SET "+set+" WHERE id = "+c.where(uid(r))[0]+" RETURNING "+userCols, c.args...)
	if isUniqueViolation(err) {
		return &apiError{Status: 409, Msg: "An account with this email already exists", Fields: map[string]string{"email": "Already registered"}}
	} else if err != nil {
		return err
	}
	return writeJSON(w, 200, u)
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) error {
	var in struct{ CurrentPassword, NewPassword string }
	if err := decode(r, &in); err != nil {
		return err
	}
	e := errs{}
	validatePassword(e, "newPassword", in.NewPassword)
	if err := e.err(); err != nil {
		return err
	}
	// Same limiter as login, so a stolen session can't brute-force the current password.
	ip := s.clientIP(r)
	if s.limiter.blocked(ip) {
		return httpErr(429, "Too many failed attempts. Try again in a few minutes.")
	}
	var hash []byte
	if err := s.DB.QueryRow(r.Context(), "SELECT password_hash FROM users WHERE id = $1", uid(r)).Scan(&hash); err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(in.CurrentPassword)) != nil {
		s.limiter.fail(ip)
		return fieldErr("currentPassword", "Current password is incorrect")
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	err = s.inTx(r.Context(), func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), "UPDATE users SET password_hash = $1 WHERE id = $2", newHash, uid(r)); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), "DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2", uid(r), sess(r).tokenHash)
		return err
	})
	if err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) clientIP(r *http.Request) string {
	if s.TrustProxy {
		// The right-most entry is the one our proxy appended; earlier ones are client-controlled.
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limiter counts failed logins per IP over a sliding window.
// shortcut: in-memory, so limits are per process; move to Postgres/Redis if running several instances.
type limiter struct {
	mu    sync.Mutex
	fails map[string][]time.Time
}

const (
	maxFails   = 10
	failWindow = 15 * time.Minute
)

func (l *limiter) recent(ip string, now time.Time) []time.Time {
	kept := l.fails[ip][:0]
	for _, t := range l.fails[ip] {
		if now.Sub(t) < failWindow {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.fails, ip)
		return nil
	}
	l.fails[ip] = kept
	return kept
}

func (l *limiter) blocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(ip, time.Now())) >= maxFails
}

func (l *limiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fails == nil {
		l.fails = map[string][]time.Time{}
	}
	now := time.Now()
	if len(l.fails) > 10000 { // bound memory under a spray of IPs
		for k := range l.fails {
			l.recent(k, now)
		}
	}
	l.fails[ip] = append(l.recent(ip, now), now)
}
