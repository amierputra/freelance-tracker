package pdf

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestMoney(t *testing.T) {
	for in, want := range map[float64]string{0: "RM 0.00", 1234: "RM 1,234.00", -50.5: "-RM 50.50", 1234567.891: "RM 1,234,567.89", 999.995: "RM 1,000.00"} {
		if got := Money(in); got != want {
			t.Errorf("Money(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestRender(t *testing.T) {
	due := "2026-12-17"
	// Enough long lines to force a page break.
	lines := make([]LineItem, 40)
	for i := range lines {
		lines[i] = LineItem{strings.Repeat("Design and development work ", 1+i%4), 100}
	}
	b, err := Render(Invoice{Number: "INV-0001", IssueDate: "2026-12-03", DueDate: &due,
		From: BillFrom{Party: Party{Name: "Studio"}}, To: Party{Name: "Client"},
		Lines: lines, Subtotal: 4000, Total: 4000, Notes: "Line one\nLine two", QR: testPNG()})
	if err != nil || !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatalf("render: %v", err)
	}
	if out := os.Getenv("PDF_OUT"); out != "" {
		os.WriteFile(out, b, 0o644)
	}
}

func testPNG() []byte {
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 64, 64))) //nolint:errcheck
	return b.Bytes()
}
