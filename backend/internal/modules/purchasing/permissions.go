package purchasing

import "mauzoretail/internal/core/authz"

// Purchasing permissions (canonical set from docs/permissions.md).
const (
	PermPOView        = "purchasing.po.view"
	PermPOCreate      = "purchasing.po.create"
	PermPOApprove     = "purchasing.po.approve"
	PermGRNCreate     = "purchasing.grn.create"
	PermInvoiceManage = "purchasing.invoice.manage"
	PermPaymentCreate = "purchasing.payment.create"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermPOView, Module: "purchasing", Description: "View purchase orders, receipts, invoices and payables"},
		authz.Permission{Code: PermPOCreate, Module: "purchasing", Description: "Create purchase requisitions and orders, close and cancel them"},
		authz.Permission{Code: PermPOApprove, Module: "purchasing", Description: "Approve purchase requisitions and orders"},
		authz.Permission{Code: PermGRNCreate, Module: "purchasing", Description: "Post goods receipts and supplier returns"},
		authz.Permission{Code: PermInvoiceManage, Module: "purchasing", Description: "Record and void supplier invoices and credit notes"},
		authz.Permission{Code: PermPaymentCreate, Module: "purchasing", Description: "Pay suppliers, apply credit notes and void payments", Sensitive: true},
	)
}
