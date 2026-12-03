// Command seed (re)creates the demo account demo@example.com / password123 with sample Malaysian freelance data.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/amierputra/freelance-tracker/backend/internal/db"
	"github.com/amierputra/freelance-tracker/backend/internal/pdf"
)

const email = "demo@example.com"

func main() {
	db.LoadDotenv()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	tz := os.Getenv("APP_TZ")
	if tz == "" {
		tz = "Asia/Kuala_Lumpur"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return seed(ctx, tx, time.Now().In(loc)) }); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Seeded", email, "/ password123")
}

func seed(ctx context.Context, tx pgx.Tx, now time.Time) error {
	// d returns the date months and days away from today.
	d := func(months, days int) string { return now.AddDate(0, months, days).Format(time.DateOnly) }
	var err error
	// id runs an INSERT ... RETURNING id; the first error sticks and later calls are no-ops.
	id := func(sql string, args ...any) int64 {
		var v int64
		if err == nil {
			err = tx.QueryRow(ctx, sql+" RETURNING id", args...).Scan(&v)
		}
		return v
	}

	if _, err := tx.Exec(ctx, "DELETE FROM users WHERE email = $1", email); err != nil {
		return err
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	uid := id("INSERT INTO users (email, password_hash, name, created_at) VALUES ($1, $2, 'Nadia Rahman', $3)", email, hash, d(-9, 0))

	from := pdf.BillFrom{
		Party: pdf.Party{Name: "Nadia Rahman Design", Email: "hello@nadiarahman.my", Phone: "+60 12-345 6789",
			Address: "Unit 12-3, Menara Bangsar\nJalan Bangsar, 59200 Kuala Lumpur"},
		BankName: "Maybank", BankAccountName: "Nadia Rahman Design", BankAccountNumber: "5140 1234 5678",
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO settings (user_id, business_name, business_email, business_phone, business_address, bank_name,
		bank_account_name, bank_account_number, invoice_notes, default_hourly_rate, onboarding_dismissed)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 120, true)`,
		uid, from.Name, from.Email, from.Phone, from.Address, from.BankName, from.BankAccountName, from.BankAccountNumber,
		"Please pay by bank transfer within 14 days. Terima kasih!"); err != nil {
		return err
	}

	type client struct {
		id                         int64
		name, company, mail, phone string
	}
	clients := map[string]*client{}
	for _, c := range []struct{ key, name, company, mail, phone, status, notes string }{
		{"kopi", "Aisyah Hassan", "Kopi Kampung Sdn Bhd", "aisyah@kopikampung.my", "+60 12-881 2211", "active", "Prefers WhatsApp. Finance dept pays on the 25th."},
		{"batik", "Lim Wei Jie", "Batik Baru Enterprise", "weijie@batikbaru.com.my", "+60 16-220 4410", "active", ""},
		{"teratai", "Dr. Priya Nair", "Teratai Wellness", "priya@terataiwellness.my", "+60 17-655 0192", "active", "Clinic in Petaling Jaya, two more outlets planned."},
		{"gerak", "Faizal Omar", "Gerak Logistics Sdn Bhd", "faizal@geraklogistics.my", "+60 3-7781 2290", "active", "PO number required on every invoice."},
		{"srimuda", "Tan Mei Ling", "Sri Muda Property", "meiling@srimuda.com.my", "+60 19-330 7781", "inactive", "Project put on hold indefinitely."},
	} {
		cl := &client{name: c.name, company: c.company, mail: c.mail, phone: c.phone}
		cl.id = id("INSERT INTO clients (user_id, name, company, email, phone, status, notes, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)",
			uid, c.name, c.company, c.mail, c.phone, c.status, c.notes, d(-8, 0))
		clients[c.key] = cl
	}

	type project struct {
		id     int64
		client *client
		title  string
	}
	newProject := func(c, title, desc, status, pricing string, amount float64, start, deadline any) project {
		pid := id(`INSERT INTO projects (user_id, client_id, title, description, status, pricing_type, amount, start_date, deadline, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, coalesce($8::date, current_date))`,
			uid, clients[c].id, title, desc, status, pricing, amount, start, deadline)
		return project{pid, clients[c], title}
	}
	pay := func(p project, label string, amount float64, status string, due, paid any) int64 {
		return id("INSERT INTO payments (user_id, project_id, label, amount, status, due_date, paid_date) VALUES ($1, $2, $3, $4, $5, $6, $7)",
			uid, p.id, label, amount, status, due, paid)
	}
	work := func(p project, date, desc string, hours float64, payment any) {
		id("INSERT INTO time_entries (user_id, project_id, date, hours, description, payment_id) VALUES ($1, $2, $3, $4, $5, $6)",
			uid, p.id, date, hours, desc, payment)
	}
	invNo := 0
	invoice := func(p project, paymentID any, issue, due, status, label string, amount float64) {
		invNo++
		to := pdf.Party{Name: p.client.name, Company: p.client.company, Email: p.client.mail, Phone: p.client.phone}
		lines := []pdf.LineItem{{Description: p.title + " - " + label, Amount: amount}}
		id(`INSERT INTO invoices (user_id, invoice_number, client_id, project_id, payment_id, issue_date, due_date, subtotal, total,
			line_items, notes, status, bill_from, bill_to) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8, $9, $10, $11, $12, $13)`,
			uid, fmt.Sprintf("INV-%04d", invNo), p.client.id, p.id, paymentID, issue, due, amount, lines,
			"Please pay by bank transfer within 14 days. Terima kasih!", status, from, to)
	}

	// Kopi Kampung: finished rebrand, live e-commerce build with an overdue milestone.
	brand := newProject("kopi", "Brand identity refresh", "Logo, colour palette, packaging for 3 blends.", "completed", "fixed", 8500, d(-8, 0), d(-5, 0))
	p := pay(brand, "Deposit (50%)", 4250, "paid", d(-8, 14), d(-7, -20))
	invoice(brand, p, d(-8, 0), d(-8, 14), "paid", "Deposit (50%)", 4250)
	p = pay(brand, "Final payment", 4250, "paid", d(-5, 14), d(-5, 10))
	invoice(brand, p, d(-5, 0), d(-5, 14), "paid", "Final payment", 4250)

	shop := newProject("kopi", "E-commerce website", "Shopify store with FPX and DuitNow QR checkout.", "in_progress", "fixed", 18000, d(-2, 0), d(0, 21))
	p = pay(shop, "Deposit (30%)", 5400, "paid", d(-2, 7), d(-2, 5))
	invoice(shop, p, d(-2, 0), d(-2, 14), "paid", "Deposit (30%)", 5400)
	p = pay(shop, "Milestone: catalogue & checkout", 7200, "sent", d(0, -5), nil)
	invoice(shop, p, d(0, -19), d(0, -5), "sent", "Milestone: catalogue & checkout", 7200)
	pay(shop, "Final payment", 5400, "pending", d(1, 0), nil)

	// Batik Baru: hourly retainer with billed and unbilled time.
	retainer := newProject("batik", "Shopify maintenance retainer", "Monthly fixes, product uploads and speed tuning.", "in_progress", "hourly", 120, d(-4, 0), nil)
	billed := pay(retainer, "Time: 14.5 h", 1740, "paid", d(-2, 0), d(-2, 3))
	for i, e := range []struct {
		desc  string
		hours float64
	}{{"Theme update and QA", 4}, {"Product upload: Raya collection", 6.5}, {"Fix checkout bug on mobile", 2.5}, {"Page speed audit", 1.5}} {
		work(retainer, d(-3, i*6), e.desc, e.hours, billed)
	}
	invoice(retainer, billed, d(-2, -10), d(-2, 4), "paid", "Time: 14.5 h", 1740)
	work(retainer, d(0, -20), "Merdeka sale banners", 3, nil)
	work(retainer, d(0, -12), "Shipping rate rules for Sabah/Sarawak", 2.5, nil)
	work(retainer, d(0, -4), "Monthly analytics report", 1.5, nil)
	work(retainer, d(0, -1), "Inventory sync fix", 2.75, nil)

	photo := newProject("batik", "Product photography microsite", "Lookbook site for the new batik line.", "completed", "fixed", 6000, d(-5, 0), d(-4, 0))
	p = pay(photo, "Full payment", 6000, "paid", d(-4, 7), d(-4, 2))
	invoice(photo, p, d(-4, -7), d(-4, 7), "paid", "Full payment", 6000)

	// Teratai Wellness: app design in review and past its deadline, plus a lead.
	app := newProject("teratai", "Booking app UI design", "Patient booking flow, 24 screens, Figma prototype.", "review", "fixed", 12000, d(-3, 0), d(0, -3))
	pay(app, "Deposit (50%)", 6000, "paid", d(-3, 7), d(-3, 4))
	pay(app, "Final payment", 6000, "pending", d(0, 7), nil)
	newProject("teratai", "Newsletter templates", "Monthly wellness newsletter in Mailchimp.", "lead", "fixed", 2500, nil, d(1, 15))

	// Gerak Logistics: hourly dashboard work with an overdue time invoice.
	fleet := newProject("gerak", "Fleet tracking dashboard", "Vue dashboard for 40 lorries, live GPS and fuel reports.", "in_progress", "hourly", 150, d(-1, -15), d(1, 10))
	paidTime := pay(fleet, "Time: 10 h", 1500, "paid", d(0, -10), d(0, -1))
	work(fleet, d(-1, -10), "Discovery workshop in Shah Alam", 4, paidTime)
	work(fleet, d(-1, -5), "Wireframes", 6, paidTime)
	overdueTime := pay(fleet, "Time: 12 h", 1800, "sent", d(0, -12), nil)
	work(fleet, d(-1, 2), "Map view and route history", 7, overdueTime)
	work(fleet, d(-1, 9), "Fuel report charts", 5, overdueTime)
	invoice(fleet, overdueTime, d(0, -26), d(0, -12), "sent", "Time: 12 h", 1800)
	work(fleet, d(0, -8), "Driver leaderboard", 3.5, nil)
	work(fleet, d(0, -3), "Alerts for idle lorries", 4.25, nil)
	newProject("gerak", "Driver onboarding microsite", "Recruitment landing page in BM and English.", "lead", "fixed", 3800, nil, nil)

	// Sri Muda: cancelled after the deposit.
	landing := newProject("srimuda", "Residensi Sri Muda landing page", "Launch page for a Shah Alam condo project.", "cancelled", "fixed", 4000, d(-7, 0), d(-6, 0))
	p = pay(landing, "Deposit (30%)", 1200, "paid", d(-7, 7), d(-7, 3))
	invoice(landing, p, d(-7, 0), d(-7, 7), "paid", "Deposit (30%)", 1200)

	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "UPDATE settings SET next_invoice_number = $1 WHERE user_id = $2", invNo+1, uid)
	return err
}
