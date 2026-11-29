package purchasing

import (
	"mauzoretail/internal/core/httpx"
)

// Purchasing errors.
var (
	ErrDocNotFound      = httpx.NewError(404, "document_not_found", "Document not found.")
	ErrSupplierNotFound = httpx.NewError(404, "supplier_not_found", "Supplier not found.")
	ErrSupplierInactive = httpx.NewError(422, "supplier_inactive", "The supplier is archived and cannot take new documents.")
	ErrBadState         = httpx.NewError(409, "bad_state", "The document is not in a state that allows this action.")
	ErrNoItems          = httpx.NewError(422, "no_items", "The document needs at least one line.")
	ErrBadQty           = httpx.NewError(422, "bad_qty", "Quantities must be positive; received quantities cannot exceed what is outstanding.")
	ErrBadAmount        = httpx.NewError(422, "bad_amount", "Amounts must be positive and allocations cannot exceed what is owed.")
	ErrOverReceive      = httpx.NewError(422, "over_receive", "Cannot receive more than what is outstanding on the order line.")
	ErrSelfApprove      = httpx.NewError(403, "self_approve", "You cannot approve a document you created.")
	ErrBranchAccess     = httpx.NewError(403, "branch_denied", "You do not have access to this branch.")
	ErrBadReason        = httpx.NewError(422, "bad_reason", "Unknown reason code.")
	ErrBadMethod        = httpx.NewError(422, "bad_method", "Unknown payment method.")
	ErrInvoiceInUse     = httpx.NewError(409, "invoice_in_use", "The invoice has payments or credits applied and cannot be voided.")
	ErrNotStocked       = httpx.NewError(422, "not_stocked", "Only stock-tracked products can go on a purchase order.")
	ErrProductInvalid   = httpx.NewError(422, "product_invalid", "Unknown product.")
	ErrAllocated        = httpx.NewError(409, "allocated", "The record is fully or partly consumed and cannot be voided.")
)
