// Package receiptfmt renders sale documents as plain-text receipts sized to
// the tenant's paper width (58mm ≈ 32 cols, 80mm ≈ 42 cols). Header/footer
// text comes from tenant settings — nothing business-specific is hardcoded.
package receiptfmt

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// Receipt is the rendered document's data — assembled by the sales module
// from the sale, its tenders and the tenant/branch identity.
type Receipt struct {
	BusinessName string
	Address      string
	Phone        string
	KRAPin       string
	Branch       string
	SaleNo       string
	Cashier      string
	Customer     string
	At           time.Time
	Items        []Line
	Subtotal     decimal.Decimal
	Discount     decimal.Decimal
	Tax          decimal.Decimal
	Total        decimal.Decimal
	Tenders      []Tender
	Paid         decimal.Decimal
	Change       decimal.Decimal
	OnCredit     decimal.Decimal
	Footer       string
}

// Line is one sold item.
type Line struct {
	Description string
	Qty         decimal.Decimal
	UnitPrice   decimal.Decimal
	Discount    decimal.Decimal
	Total       decimal.Decimal
}

// Tender is one applied payment.
type Tender struct {
	Label     string
	Reference string
	Amount    decimal.Decimal
}

// WidthForPaper maps paper mm to character columns.
func WidthForPaper(mm int) int {
	if mm <= 58 {
		return 32
	}
	return 42
}

// Render produces the plain-text receipt at width columns.
func Render(r Receipt, width int) string {
	if width < 24 {
		width = 24
	}
	var b strings.Builder
	center := func(s string) {
		b.WriteString(padCenter(s, width) + "\n")
	}
	row := func(l, v string) {
		b.WriteString(padRow(l, v, width) + "\n")
	}
	hr := func() {
		b.WriteString(strings.Repeat("-", width) + "\n")
	}

	center(r.BusinessName)
	if r.Address != "" {
		center(r.Address)
	}
	if r.Phone != "" {
		center("Tel: " + r.Phone)
	}
	if r.KRAPin != "" {
		center("PIN: " + r.KRAPin)
	}
	hr()
	row("Branch:", r.Branch)
	row("Receipt:", r.SaleNo)
	row("Date:", r.At.Format("02 Jan 2006 15:04"))
	if r.Cashier != "" {
		row("Served by:", r.Cashier)
	}
	if r.Customer != "" {
		row("Customer:", r.Customer)
	}
	hr()
	for _, it := range r.Items {
		row(fit(it.Description, width-len(it.Total.String())-1), it.Total.String())
		qty := strings.TrimRight(strings.TrimRight(it.Qty.String(), "0"), ".")
		detail := fmt.Sprintf("  %s x %s", qty, it.UnitPrice.String())
		if it.Discount.IsPositive() {
			detail += " (-" + it.Discount.String() + ")"
		}
		b.WriteString(fit(detail, width) + "\n")
	}
	hr()
	row("Subtotal", r.Subtotal.String())
	if r.Discount.IsPositive() {
		row("Discount", "-"+r.Discount.String())
	}
	if r.Tax.IsPositive() {
		row("VAT (incl.)", r.Tax.String())
	}
	row("TOTAL", r.Total.String())
	hr()
	for _, t := range r.Tenders {
		label := t.Label
		if t.Reference != "" {
			label += " " + t.Reference
		}
		row(fit(label, width-len(t.Amount.String())-1), t.Amount.String())
	}
	if r.Change.IsPositive() {
		row("Change", r.Change.String())
	}
	if r.OnCredit.IsPositive() {
		row("On credit", r.OnCredit.String())
	}
	hr()
	if r.Footer != "" {
		for _, ln := range strings.Split(r.Footer, "\n") {
			center(strings.TrimSpace(ln))
		}
	}
	center("Thank you for shopping with us")
	return b.String()
}

func padCenter(s string, w int) string {
	s = fit(s, w)
	pad := (w - len(s)) / 2
	return strings.Repeat(" ", pad) + s
}

func padRow(l, v string, w int) string {
	room := w - len(v)
	if room < 1 {
		return fit(l+v, w)
	}
	l = fit(l, room-1)
	return l + strings.Repeat(" ", room-len(l)) + v
}

func fit(s string, w int) string {
	if len(s) <= w {
		return s
	}
	if w <= 2 {
		return s[:w]
	}
	return s[:w-2] + ".."
}
