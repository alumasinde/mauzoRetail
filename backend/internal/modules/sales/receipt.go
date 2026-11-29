package sales

import (
	"context"
	"strings"

	"mauzoretail/internal/core/identity"
	"mauzoretail/pkg/receiptfmt"
)

// Receipt builds the printable document for a completed sale: business
// identity, lines, tax breakdown and tenders — tenant-configured footer and
// paper width via settings.
func (s *Service) Receipt(ctx context.Context, actor identity.Actor, pub string) (receiptfmt.Receipt, int, error) {
	sale, err := s.Get(ctx, actor, pub)
	if err != nil {
		return receiptfmt.Receipt{}, 0, err
	}
	if sale.Status == StatusDraft || sale.Status == StatusHeld || sale.Status == StatusCancelled {
		return receiptfmt.Receipt{}, 0, ErrBadState
	}
	r := receiptfmt.Receipt{
		Branch: sale.BranchName, SaleNo: sale.SaleNo, Cashier: sale.SellerName,
		Customer: sale.CustomerName, Subtotal: sale.Subtotal, Discount: sale.DiscountTotal,
		Tax: sale.TaxTotal, Total: sale.Total, Paid: sale.AmountPaid, OnCredit: sale.OnCredit,
	}
	if sale.CompletedAt != nil {
		r.At = *sale.CompletedAt
	}
	for _, it := range sale.Items {
		r.Items = append(r.Items, receiptfmt.Line{
			Description: it.Description, Qty: it.Qty, UnitPrice: it.UnitPrice,
			Discount: it.DiscountAmount, Total: it.LineTotal,
		})
	}
	pays, err := s.payments.TendersForSale(ctx, s.conn, sale.ID)
	if err != nil {
		return r, 0, err
	}
	for _, p := range pays {
		t := receiptfmt.Tender{Label: p.MethodLabel, Amount: p.Amount}
		if p.Reference != nil {
			t.Reference = *p.Reference
		}
		r.Tenders = append(r.Tenders, t)
	}
	if s.tenants != nil {
		if t, err := s.tenants.ByID(ctx, actor.TenantID); err == nil {
			r.BusinessName = t.Name
			if t.Address != nil {
				r.Address = *t.Address
			}
			if t.Phone != nil {
				r.Phone = *t.Phone
			}
			if t.KRAPin != nil {
				r.KRAPin = *t.KRAPin
			}
		}
	}
	width := 42
	if s.receipt != nil {
		footer, mm := s.receipt(ctx, actor.TenantID)
		r.Footer = strings.TrimSpace(footer)
		if mm > 0 {
			width = receiptfmt.WidthForPaper(mm)
		}
	}
	return r, width, nil
}
