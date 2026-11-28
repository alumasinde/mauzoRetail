package inventory

import "mauzoretail/internal/core/authz"

// Inventory permissions (canonical set from docs/permissions.md).
const (
	PermStockView        = "inventory.stock.view"
	PermAdjustCreate     = "inventory.adjust.create"
	PermAdjustApprove    = "inventory.adjust.approve"
	PermTransferCreate   = "inventory.transfer.create"
	PermTransferDispatch = "inventory.transfer.dispatch"
	PermTransferReceive  = "inventory.transfer.receive"
	PermCountManage      = "inventory.count.manage"
	PermCountPost        = "inventory.count.post"
	PermAllocationManage = "inventory.allocation.manage"
)

func init() {
	authz.Define(
		authz.Permission{Code: PermStockView, Module: "inventory", Description: "View stock balances, movements, locations and alerts"},
		authz.Permission{Code: PermAdjustCreate, Module: "inventory", Description: "Create stock adjustments, receive stock, record wastage and reorder levels", Sensitive: true},
		authz.Permission{Code: PermAdjustApprove, Module: "inventory", Description: "Approve and post stock adjustments", Sensitive: true},
		authz.Permission{Code: PermTransferCreate, Module: "inventory", Description: "Create, approve and cancel branch transfers"},
		authz.Permission{Code: PermTransferDispatch, Module: "inventory", Description: "Dispatch branch transfers"},
		authz.Permission{Code: PermTransferReceive, Module: "inventory", Description: "Receive branch transfers and flag discrepancies"},
		authz.Permission{Code: PermCountManage, Module: "inventory", Description: "Run stocktakes and enter counts", Sensitive: true},
		authz.Permission{Code: PermCountPost, Module: "inventory", Description: "Post stocktake variances to the ledger", Sensitive: true},
		authz.Permission{Code: PermAllocationManage, Module: "inventory", Description: "Manage terminal stock allocations"},
	)
}
