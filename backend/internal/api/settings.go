package api

import (
	"net/http"
)

type Settings struct {
	BusinessName      string  `json:"businessName"`
	BusinessEmail     string  `json:"businessEmail"`
	BusinessPhone     string  `json:"businessPhone"`
	BusinessAddress   string  `json:"businessAddress"`
	BankName          string  `json:"bankName"`
	BankAccountName   string  `json:"bankAccountName"`
	BankAccountNumber string  `json:"bankAccountNumber"`
	InvoicePrefix     string  `json:"invoicePrefix"`
	NextInvoiceNumber int     `json:"nextInvoiceNumber"`
	InvoiceNotes      string  `json:"invoiceNotes"`
	PaymentTermsDays  int     `json:"paymentTermsDays"`
	DefaultHourlyRate float64 `json:"defaultHourlyRate"`
	RemindersEnabled  bool    `json:"remindersEnabled"`
	HasDuitNowQR      bool    `json:"hasDuitNowQr"`
	EmailMode         string  `json:"emailMode" db:"-"` // "smtp", or "log" when the server prints emails instead of sending
}

const settingsCols = `business_name, business_email, business_phone, business_address,
	bank_name, bank_account_name, bank_account_number, invoice_prefix, next_invoice_number,
	invoice_notes, payment_terms_days, default_hourly_rate::float8 AS default_hourly_rate,
	reminders_enabled, duitnow_qr IS NOT NULL AS has_duitnow_qr`

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) error {
	st, err := one[Settings](r.Context(), s.DB, "SELECT "+settingsCols+" FROM settings WHERE user_id = $1", uid(r))
	if err != nil {
		return err
	}
	st.EmailMode = s.MailMode
	return writeJSON(w, 200, st)
}

func (s *Server) updateSettings(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		BusinessName, BusinessEmail, BusinessPhone, BusinessAddress Opt[string]
		BankName, BankAccountName, BankAccountNumber                Opt[string]
		InvoicePrefix, InvoiceNotes                                 Opt[string]
		NextInvoiceNumber, PaymentTermsDays                         Opt[int]
		DefaultHourlyRate                                           Opt[float64]
		RemindersEnabled                                            Opt[bool]
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	e := errs{}
	c := cols{}
	texts := []struct {
		key, col string
		o        *Opt[string]
		max      int
	}{
		{"businessName", "business_name", &in.BusinessName, 255},
		{"businessPhone", "business_phone", &in.BusinessPhone, 64},
		{"businessAddress", "business_address", &in.BusinessAddress, 1000},
		{"bankName", "bank_name", &in.BankName, 255},
		{"bankAccountName", "bank_account_name", &in.BankAccountName, 255},
		{"bankAccountNumber", "bank_account_number", &in.BankAccountNumber, 64},
		{"invoiceNotes", "invoice_notes", &in.InvoiceNotes, 2000},
	}
	for _, t := range texts {
		e.text(t.key, t.o, t.max, false, false)
		if t.o.Set {
			c.set(t.col, t.o.V)
		}
	}
	e.email("businessEmail", &in.BusinessEmail, false, false)
	if in.BusinessEmail.Set {
		c.set("business_email", in.BusinessEmail.V)
	}
	e.text("invoicePrefix", &in.InvoicePrefix, 20, true, false)
	if in.InvoicePrefix.Set {
		c.set("invoice_prefix", in.InvoicePrefix.V)
	}
	if o := in.NextInvoiceNumber; o.Set {
		if o.Null || o.V < 1 || o.V > 1e9 {
			e["nextInvoiceNumber"] = "Must be at least 1"
		}
		c.set("next_invoice_number", o.V)
	}
	if o := in.PaymentTermsDays; o.Set {
		if o.Null || o.V < 0 || o.V > 365 {
			e["paymentTermsDays"] = "Must be between 0 and 365"
		}
		c.set("payment_terms_days", o.V)
	}
	e.money("defaultHourlyRate", &in.DefaultHourlyRate, 0, false)
	if in.DefaultHourlyRate.Set {
		c.set("default_hourly_rate", in.DefaultHourlyRate.V)
	}
	if o := in.RemindersEnabled; o.Set {
		if o.Null {
			e["remindersEnabled"] = "Required"
		}
		c.set("reminders_enabled", o.V)
	}
	if err := e.err(); err != nil {
		return err
	}
	if set, ok := c.update(); ok {
		if _, err := s.DB.Exec(r.Context(), "UPDATE settings SET "+set+", updated_at = now() WHERE user_id = "+c.where(uid(r))[0], c.args...); err != nil {
			return err
		}
	}
	return s.getSettings(w, r)
}

func (s *Server) onboarding(w http.ResponseWriter, r *http.Request) error {
	var hasName, dismissed, clients, projects, payments, invoices bool
	err := s.DB.QueryRow(r.Context(), `SELECT business_name <> '', onboarding_dismissed,
		EXISTS (SELECT 1 FROM clients WHERE user_id = $1),
		EXISTS (SELECT 1 FROM projects WHERE user_id = $1),
		EXISTS (SELECT 1 FROM payments WHERE user_id = $1),
		EXISTS (SELECT 1 FROM invoices WHERE user_id = $1)
		FROM settings WHERE user_id = $1`, uid(r)).Scan(&hasName, &dismissed, &clients, &projects, &payments, &invoices)
	if err != nil {
		return err
	}
	type step struct {
		Key   string `json:"key"`
		Label string `json:"label"`
		To    string `json:"to"`
		Done  bool   `json:"done"`
	}
	steps := []step{
		{"settings", "Add your business info", "/settings/business", hasName},
		{"clients", "Add your first client", "/clients", clients},
		{"projects", "Create a project for that client", "/projects/new", projects},
		{"payments", "Add a payment to the project", "/projects", payments},
		{"invoices", "Generate an invoice", "/invoices", invoices},
	}
	allDone := true
	for _, st := range steps {
		allDone = allDone && st.Done
	}
	return writeJSON(w, 200, map[string]any{"steps": steps, "allDone": allDone, "dismissed": dismissed})
}

func (s *Server) dismissOnboarding(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Dismissed Opt[bool] }
	if err := decode(r, &in); err != nil {
		return err
	}
	if !in.Dismissed.has() {
		return fieldErr("dismissed", "Required")
	}
	if _, err := s.DB.Exec(r.Context(), "UPDATE settings SET onboarding_dismissed = $1 WHERE user_id = $2", in.Dismissed.V, uid(r)); err != nil {
		return err
	}
	return noContent(w)
}
