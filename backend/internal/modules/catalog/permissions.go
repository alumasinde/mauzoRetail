package catalog

import "mauzoretail/internal/core/authz"

// Catalog permissions (docs/permissions.md §1).
const (
	PermProductView   = "catalog.product.view"
	PermProductManage = "catalog.product.manage"
	PermImport        = "catalog.import.run"
	PermSupplier      = "suppliers.supplier.manage"
	PermSupplierView  = "suppliers.supplier.view"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermProductView, Module: "catalog", Description: "View products"},
		authz.Permission{Code: PermProductManage, Module: "catalog", Description: "Manage products, variants, barcodes, categories, brands, UoM"},
		authz.Permission{Code: PermImport, Module: "catalog", Description: "Bulk import/export"},
		authz.Permission{Code: PermSupplier, Module: "suppliers", Description: "Manage supplier records"},
		authz.Permission{Code: PermSupplierView, Module: "suppliers", Description: "View supplier records and contacts"},
	)
}
