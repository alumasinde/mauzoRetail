package inventory

import (
	"github.com/go-chi/chi/v5"

	mw "mauzoretail/internal/core/middleware"
)

// TenantRoutes wires /t/inventory. Stock changes only ever happen through
// these endpoints → service → ledger; there is no "set balance" API.
func TenantRoutes(r chi.Router, h *Handler, d *DocsHandler) {
	r.Route("/inventory", func(r chi.Router) {
		r.With(mw.Can(PermStockView)).Get("/locations", h.Locations)

		r.With(mw.Can(PermStockView)).Get("/balances", h.Balances)
		r.With(mw.Can(PermStockView)).Get("/movements", h.Movements)
		r.With(mw.Can(PermStockView)).Get("/batches", h.Batches)
		r.With(mw.Can(PermStockView)).Get("/expiring", h.Expiring)
		r.With(mw.Can(PermStockView)).Get("/valuation", h.Valuations)
		r.With(mw.Can(PermStockView)).Get("/reorders", h.Reorders)

		r.With(mw.Can(PermAdjustCreate)).Post("/receive", h.Receive)
		r.With(mw.Can(PermAdjustCreate)).Post("/wastage", h.Wastage)

		r.With(mw.Can(PermStockView)).Get("/serials", h.Serials)
		r.With(mw.Can(PermStockView)).Get("/serials/lookup", h.LookupSerial)
		r.With(mw.Can(PermAllocationManage)).Post("/reserve", h.Reserve)
		r.With(mw.Can(PermAllocationManage)).Post("/release", h.Release)

		r.With(mw.Can(PermStockView)).Get("/adjustments", d.ListAdjustments)
		r.With(mw.Can(PermAdjustCreate)).Post("/adjustments", d.CreateAdjustment)
		r.With(mw.Can(PermStockView)).Get("/adjustments/{id}", d.GetAdjustment)
		r.With(mw.Can(PermAdjustApprove)).Post("/adjustments/{id}/approve", d.DecideAdjustment(true))
		r.With(mw.Can(PermAdjustApprove)).Post("/adjustments/{id}/reject", d.DecideAdjustment(false))
		r.With(mw.Can(PermAdjustApprove)).Post("/adjustments/{id}/post", d.PostAdjustment)

		r.With(mw.Can(PermStockView)).Get("/transfers", d.ListTransfers)
		r.With(mw.Can(PermTransferCreate)).Post("/transfers", d.CreateTransfer)
		r.With(mw.Can(PermStockView)).Get("/transfers/{id}", d.GetTransfer)
		r.With(mw.Can(PermTransferCreate)).Post("/transfers/{id}/approve", d.ApproveTransfer)
		r.With(mw.Can(PermTransferDispatch)).Post("/transfers/{id}/dispatch", d.DispatchTransfer)
		r.With(mw.Can(PermTransferReceive)).Post("/transfers/{id}/receive", d.ReceiveTransfer)
		r.With(mw.Can(PermTransferCreate)).Post("/transfers/{id}/cancel", d.CancelTransfer)

		r.With(mw.Can(PermStockView)).Get("/counts", d.ListCounts)
		r.With(mw.Can(PermCountManage)).Post("/counts", d.CreateCount)
		r.With(mw.Can(PermStockView)).Get("/counts/{id}", d.GetCount)
		r.With(mw.Can(PermCountManage)).Put("/counts/{id}/items", d.SetCounted)
		r.With(mw.Can(PermCountPost)).Post("/counts/{id}/post", d.PostCount)
		r.With(mw.Can(PermCountManage)).Post("/counts/{id}/cancel", d.CancelCount)
	})
}
