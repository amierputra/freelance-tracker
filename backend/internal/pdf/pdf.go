// Package pdf renders invoices as A4 PDFs.
package pdf

import (
	_ "embed"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/signintech/gopdf"
)

// IBM Plex Sans, SIL Open Font License 1.1 (see fonts/OFL.txt).
var (
	//go:embed fonts/IBMPlexSans-Regular.ttf
	regularTTF []byte
	//go:embed fonts/IBMPlexSans-SemiBold.ttf
	boldTTF []byte
)

type LineItem struct {
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
}

type Party struct {
	Name    string `json:"name"`
	Company string `json:"company"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

type BillFrom struct {
	Party
	BankName          string `json:"bankName"`
	BankAccountName   string `json:"bankAccountName"`
	BankAccountNumber string `json:"bankAccountNumber"`
}

type Invoice struct {
	Number, Status, IssueDate string
	DueDate                   *string
	From                      BillFrom
	To                        Party
	Lines                     []LineItem
	Subtotal, Total           float64
	Notes                     string
	QR                        []byte // DuitNow QR image (PNG or JPEG), printed beside the payment details
}

const (
	pageW, pageH = 595.0, 842.0
	margin       = 50.0
	right        = pageW - margin
	bottom       = pageH - 60
)

type rgb [3]uint8

var (
	ink    = rgb{17, 24, 39}
	muted  = rgb{107, 114, 128}
	rule   = rgb{229, 231, 235}
	tint   = rgb{243, 244, 246}
	accent = rgb{15, 118, 110}
	green  = rgb{21, 128, 61}
)

type doc struct {
	gopdf.GoPdf
	y   float64
	err error
	inv *Invoice
}

func (d *doc) font(bold bool, size float64, c rgb) {
	family := "regular"
	if bold {
		family = "bold"
	}
	if err := d.SetFont(family, "", size); err != nil && d.err == nil {
		d.err = err
	}
	d.SetTextColor(c[0], c[1], c[2])
}

func (d *doc) width(s string) float64 {
	w, _ := d.MeasureTextWidth(s)
	return w
}

// text draws s with its top-left (or top-right when alignRight) at x, y.
func (d *doc) text(x, y float64, s string, alignRight bool) {
	if alignRight {
		x -= d.width(s)
	}
	d.SetXY(x, y)
	if err := d.Cell(nil, s); err != nil && d.err == nil {
		d.err = err
	}
}

// wrap splits s into lines that fit width, keeping explicit newlines.
func (d *doc) wrap(s string, width float64) []string {
	var out []string
	for _, para := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		if strings.TrimSpace(para) == "" {
			out = append(out, "")
			continue
		}
		lines, err := d.SplitTextWithWordWrap(para, width)
		if err != nil {
			lines = []string{para}
		}
		out = append(out, lines...)
	}
	return out
}

func (d *doc) hline(x1, x2, y float64, c rgb, w float64) {
	d.SetStrokeColor(c[0], c[1], c[2])
	d.SetLineWidth(w)
	d.Line(x1, y, x2, y)
}

func (d *doc) fill(x, y, w, h float64, c rgb) {
	d.SetFillColor(c[0], c[1], c[2])
	d.RectFromUpperLeftWithStyle(x, y, w, h, "F")
}

// need starts a new page when h more points don't fit.
func (d *doc) need(h float64) {
	if d.y+h > bottom {
		d.newPage()
		d.y = margin + 10
	}
}

func (d *doc) newPage() {
	d.AddPage()
	d.fill(0, 0, pageW, 6, accent)
	d.font(false, 8, muted)
	d.text(margin, pageH-40, d.inv.Number, false)
	d.text(right, pageH-40, fmt.Sprintf("Page %d", d.GetNumberOfPages()), true)
}

// Render returns the invoice as PDF bytes.
func Render(inv Invoice) ([]byte, error) {
	d := &doc{inv: &inv}
	d.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	d.SetInfo(gopdf.PdfInfo{Title: "Invoice " + inv.Number, Author: inv.From.Name, CreationDate: time.Now()})
	if err := d.AddTTFFontData("regular", regularTTF); err != nil {
		return nil, err
	}
	if err := d.AddTTFFontData("bold", boldTTF); err != nil {
		return nil, err
	}
	d.newPage()

	// Header: title and number on the left, sender on the right.
	top := 50.0
	d.font(true, 26, ink)
	d.text(margin, top, "INVOICE", false)
	d.font(false, 11, muted)
	d.text(margin, top+34, inv.Number, false)
	if inv.Status == "paid" {
		d.font(true, 11, green)
		d.text(margin+d.width(inv.Number)+14, top+34, "PAID", false)
	}
	d.font(true, 12, ink)
	d.text(right, top+2, inv.From.Name, true)
	ry := top + 20
	d.font(false, 9, muted)
	for _, l := range nonEmpty(append([]string{inv.From.Company, inv.From.Email, inv.From.Phone}, d.wrap(inv.From.Address, 220)...)) {
		d.text(right, ry, l, true)
		ry += 13
	}
	d.y = math.Max(top+60, ry) + 14
	d.hline(margin, right, d.y, rule, 1)
	d.y += 22

	// Bill to on the left, dates on the right.
	d.font(true, 8, muted)
	d.text(margin, d.y, "BILL TO", false)
	metaX := 360.0
	meta := [][2]string{{"Invoice no.", inv.Number}, {"Issue date", LongDate(inv.IssueDate)}}
	if inv.DueDate != nil {
		meta = append(meta, [2]string{"Due date", LongDate(*inv.DueDate)})
	}
	my := d.y
	for _, m := range meta {
		d.font(false, 9, muted)
		d.text(metaX, my, m[0], false)
		d.font(true, 9, ink)
		d.text(right, my, m[1], true)
		my += 16
	}
	by := d.y + 15
	d.font(true, 11, ink)
	d.text(margin, by, inv.To.Name, false)
	by += 17
	d.font(false, 9, muted)
	for _, l := range nonEmpty(append([]string{inv.To.Company, inv.To.Email, inv.To.Phone}, d.wrap(inv.To.Address, 260)...)) {
		d.text(margin, by, l, false)
		by += 13
	}
	d.y = math.Max(by, my) + 26

	// Line items.
	descW := right - margin - 150
	d.fill(margin, d.y, right-margin, 24, tint)
	d.font(true, 8, muted)
	d.text(margin+10, d.y+8, "DESCRIPTION", false)
	d.text(right-10, d.y+8, "AMOUNT", true)
	d.y += 24
	for _, li := range inv.Lines {
		d.font(false, 10, ink)
		lines := d.wrap(li.Description, descW)
		h := float64(len(lines))*14 + 16
		d.need(h)
		d.font(false, 10, ink) // a page break switches to the footer font
		for i, l := range lines {
			d.text(margin+10, d.y+9+float64(i)*14, l, false)
		}
		d.text(right-10, d.y+9, Money(li.Amount), true)
		d.y += h
		d.hline(margin, right, d.y, rule, 0.6)
	}

	// Totals.
	d.need(70)
	d.y += 14
	tx := 340.0
	d.font(false, 10, muted)
	d.text(tx, d.y, "Subtotal", false)
	d.font(false, 10, ink)
	d.text(right-10, d.y, Money(inv.Subtotal), true)
	d.y += 22
	d.hline(tx, right, d.y, ink, 1)
	d.y += 10
	d.font(true, 13, ink)
	d.text(tx, d.y, "Total due", false)
	d.text(right-10, d.y, Money(inv.Total), true)
	d.y += 50

	// Payment details.
	bank := [][2]string{{"Bank", inv.From.BankName}, {"Account name", inv.From.BankAccountName}, {"Account number", inv.From.BankAccountNumber}}
	var rows [][2]string
	for _, b := range bank {
		if b[1] != "" {
			rows = append(rows, b)
		}
	}
	if len(rows) > 0 || len(inv.QR) > 0 {
		const qr = 96.0
		h := 30 + float64(len(rows))*15
		if len(inv.QR) > 0 {
			h = max(h, qr+30)
		}
		d.need(h)
		top := d.y
		d.font(true, 8, muted)
		d.text(margin, d.y, "PAYMENT DETAILS", false)
		d.y += 16
		for _, b := range rows {
			d.font(false, 9, muted)
			d.text(margin, d.y, b[0], false)
			d.font(true, 9, ink)
			d.text(margin+95, d.y, b[1], false)
			d.y += 15
		}
		if len(inv.QR) > 0 {
			img, err := gopdf.ImageHolderByBytes(inv.QR)
			if err == nil {
				err = d.ImageByHolder(img, right-qr, top, &gopdf.Rect{W: qr, H: qr})
			}
			if err != nil {
				return nil, fmt.Errorf("duitnow qr: %w", err)
			}
			d.font(false, 8, muted)
			d.text(right-qr/2-d.width("Scan to pay (DuitNow)")/2, top+qr+6, "Scan to pay (DuitNow)", false)
		}
		d.y = top + h - 10
	}

	// Notes.
	if strings.TrimSpace(inv.Notes) != "" {
		d.need(40)
		d.font(true, 8, muted)
		d.text(margin, d.y, "NOTES", false)
		d.y += 16
		d.font(false, 9, muted)
		for _, l := range d.wrap(inv.Notes, right-margin) {
			d.need(13)
			d.font(false, 9, muted)
			d.text(margin, d.y, l, false)
			d.y += 13
		}
	}

	if d.err != nil {
		return nil, d.err
	}
	return d.GetBytesPdfReturnErr()
}

func nonEmpty(in []string) []string {
	var out []string
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func LongDate(s string) string {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return s
	}
	return t.Format("2 Jan 2006")
}

// Money formats an amount as "RM 1,234.00" (negative: "-RM 50.00").
func Money(v float64) string {
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	cents := int64(math.Round(v * 100))
	whole := fmt.Sprint(cents / 100)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	return fmt.Sprintf("%sRM %s.%02d", sign, whole, cents%100)
}
