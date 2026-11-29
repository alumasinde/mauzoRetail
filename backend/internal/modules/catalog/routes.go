package catalog

import (
	"github.com/go-chi/chi/v5"

	mw "mauzoretail/internal/core/middleware"
)

// TenantRoutes wires /t/catalog. Every route requires the catalog module via
// its permission (mw.Can rejects with module_disabled when it's off);
// supplier endpoints additionally require the suppliers module.
func TenantRoutes(r chi.Router, h *Handler, th *TaxonomyHandler) {
	r.Route("/catalog", func(r chi.Router) {
		r.With(mw.Can(PermProductView)).Get("/overview", h.Overview)
		// pos.use cashiers search the catalogue from the till (read-only).
		r.With(mw.CanAny(PermProductView, "pos.use")).Get("/products", h.List)
		r.With(mw.Can(PermProductManage)).Post("/products", h.Create)
		r.With(mw.Can(PermImport)).Post("/products/import", h.Import)
		r.With(mw.Can(PermImport)).Get("/products/export", h.Export)
		r.With(mw.Can(PermProductView)).Get("/products/{id}", h.Get)
		r.With(mw.Can(PermProductManage)).Patch("/products/{id}", h.Update)
		r.With(mw.Can(PermProductManage)).Delete("/products/{id}", h.Archive)
		r.With(mw.Can(PermProductView)).Get("/products/{id}/reorder", h.GetReorder)
		r.With(mw.Can(PermProductManage)).Put("/products/{id}/reorder", h.PutReorder)
		r.With(mw.Can(PermProductManage)).Post("/products/{id}/images", h.UploadImage)
		r.With(mw.Can(PermProductView)).Get("/images/{id}", h.ServeImage)
		r.With(mw.Can(PermProductManage)).Delete("/images/{id}", h.DeleteImage)
		r.With(mw.Can(PermProductView)).Get("/lookup", h.Lookup)
		r.With(mw.Can(PermProductView)).Get("/labels", h.Labels)

		r.With(mw.Can(PermProductView)).Get("/categories", th.ListCategories)
		r.With(mw.Can(PermProductManage)).Post("/categories", th.CreateCategory)
		r.With(mw.Can(PermProductManage)).Patch("/categories/{id}", th.UpdateCategory)
		r.With(mw.Can(PermProductManage)).Delete("/categories/{id}", th.DeleteCategory)
		r.With(mw.Can(PermProductView)).Get("/brands", th.ListBrands)
		r.With(mw.Can(PermProductManage)).Post("/brands", th.CreateBrand)
		r.With(mw.Can(PermProductManage)).Patch("/brands/{id}", th.UpdateBrand)
		r.With(mw.Can(PermProductManage)).Delete("/brands/{id}", th.DeleteBrand)
		r.With(mw.Can(PermProductView)).Get("/units", th.ListUnits)
		r.With(mw.Can(PermProductManage)).Post("/units", th.CreateUnit)

		r.With(mw.Can(PermSupplierView)).Get("/suppliers", h.ListSuppliers)
		r.With(mw.Can(PermSupplier)).Post("/suppliers", h.CreateSupplier)
		r.With(mw.Can(PermSupplierView)).Get("/suppliers/{id}", h.GetSupplier)
		r.With(mw.Can(PermSupplier)).Patch("/suppliers/{id}", h.UpdateSupplier)
		r.With(mw.Can(PermSupplier)).Delete("/suppliers/{id}", h.ArchiveSupplier)
		r.With(mw.Can(PermSupplier)).Post("/suppliers/{id}/contacts", h.AddContact)
		r.With(mw.Can(PermSupplier)).Patch("/suppliers/{id}/contacts/{cid}", h.UpdateContact)
		r.With(mw.Can(PermSupplier)).Delete("/suppliers/{id}/contacts/{cid}", h.DeleteContact)
	})
}
