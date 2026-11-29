package purchasing

import (
	"github.com/go-chi/chi/v5"

	mw "mauzoretail/internal/core/middleware"
)

// TenantRoutes wires /t/purchasing. Stock only moves through receipts and
// returns (both funnel to PostStockInTx); payables stay derived from documents.
func TenantRoutes(r chi.Router, h *Handler, f *FinHandler) {
	r.Route("/purchasing", func(r chi.Router) {
		r.With(mw.Can(PermPOView)).Get("/requisitions", h.ListRequisitions)
		r.With(mw.Can(PermPOCreate)).Post("/requisitions", h.CreateRequisition)
		r.With(mw.Can(PermPOView)).Get("/requisitions/{id}", h.GetRequisition)
		r.With(mw.Can(PermPOCreate)).Post("/requisitions/{id}/submit", h.SubmitRequisition)
		r.With(mw.Can(PermPOApprove)).Post("/requisitions/{id}/approve", h.ApproveRequisition)
		r.With(mw.Can(PermPOApprove)).Post("/requisitions/{id}/reject", h.RejectRequisition)
		r.With(mw.Can(PermPOCreate)).Post("/requisitions/{id}/cancel", h.CancelRequisition)
		r.With(mw.Can(PermPOCreate)).Post("/requisitions/{id}/convert", h.ConvertRequisition)

		r.With(mw.Can(PermPOView)).Get("/orders", h.ListPOs)
		r.With(mw.Can(PermPOCreate)).Post("/orders", h.CreatePO)
		r.With(mw.Can(PermPOView)).Get("/orders/{id}", h.GetPO)
		r.With(mw.Can(PermPOCreate)).Put("/orders/{id}", h.UpdatePO)
		r.With(mw.Can(PermPOApprove)).Post("/orders/{id}/approve", h.ApprovePO)
		r.With(mw.Can(PermPOCreate)).Post("/orders/{id}/cancel", h.CancelPO)
		r.With(mw.Can(PermPOCreate)).Post("/orders/{id}/close", h.ClosePO)

		r.With(mw.Can(PermPOView)).Get("/receipts", h.ListReceipts)
		r.With(mw.Can(PermGRNCreate)).Post("/receipts", h.CreateReceipt)
		r.With(mw.Can(PermPOView)).Get("/receipts/{id}", h.GetReceipt)

		r.With(mw.Can(PermPOView)).Get("/invoices", f.ListInvoices)
		r.With(mw.Can(PermPOView)).Get("/invoices/open", f.OpenInvoices)
		r.With(mw.Can(PermInvoiceManage)).Post("/invoices", f.CreateInvoice)
		r.With(mw.Can(PermPOView)).Get("/invoices/{id}", f.GetInvoice)
		r.With(mw.Can(PermInvoiceManage)).Post("/invoices/{id}/void", f.VoidInvoice)

		r.With(mw.Can(PermPOView)).Get("/payments", f.ListPayments)
		r.With(mw.Can(PermPaymentCreate)).Post("/payments", f.CreatePayment)
		r.With(mw.Can(PermPOView)).Get("/payments/{id}", f.GetPayment)
		r.With(mw.Can(PermPaymentCreate)).Post("/payments/{id}/void", f.VoidPayment)

		r.With(mw.Can(PermPOView)).Get("/credit-notes", f.ListCreditNotes)
		r.With(mw.Can(PermInvoiceManage)).Post("/credit-notes", f.CreateCreditNote)
		r.With(mw.Can(PermPOView)).Get("/credit-notes/{id}", f.GetCreditNote)
		r.With(mw.Can(PermPaymentCreate)).Post("/credit-notes/{id}/apply", f.ApplyCreditNote)
		r.With(mw.Can(PermInvoiceManage)).Post("/credit-notes/{id}/void", f.VoidCreditNote)

		r.With(mw.Can(PermPOView)).Get("/returns", f.ListReturns)
		r.With(mw.Can(PermGRNCreate)).Post("/returns", f.CreateReturn)
		r.With(mw.Can(PermPOView)).Get("/returns/{id}", f.GetReturn)

		r.With(mw.Can(PermPOView)).Get("/payables", f.Payables)
		r.With(mw.Can(PermPOView)).Get("/prices", f.Prices)
		r.With(mw.Can(PermPOView)).Get("/history", f.History)
	})
}
