package sales

import "mauzoretail/internal/core/httpx"

// Sales errors.
var (
	ErrNotFound         = httpx.NewError(404, "sale_not_found", "Sale not found.")
	ErrQuoteNotFound    = httpx.NewError(404, "quote_not_found", "Quotation not found.")
	ErrBadState         = httpx.NewError(409, "bad_state", "The document is not in a state that allows this action.")
	ErrBranchAccess     = httpx.NewError(403, "branch_denied", "You do not have access to this branch.")
	ErrEmptySale        = httpx.NewError(422, "empty_sale", "The sale needs at least one line.")
	ErrCustomer         = httpx.NewError(422, "customer_invalid", "Unknown or archived customer.")
	ErrCustomerRequired = httpx.NewError(422, "customer_required", "A credit sale needs a customer.")
	ErrCreditDenied     = httpx.NewError(403, "credit_denied", "You cannot sell on credit.")
	ErrCreditLimit      = httpx.NewError(422, "credit_limit", "This exceeds the customer's credit limit.")
	ErrDiscountLimit    = httpx.NewError(403, "discount_limit", "Discount exceeds your role limit.")
	ErrOverrideDenied   = httpx.NewError(403, "price_override_denied", "You cannot override prices.")
	ErrVoidDenied       = httpx.NewError(403, "void_denied", "You cannot void sales.")
	ErrUnderpaid        = httpx.NewError(422, "underpaid", "Tenders do not cover the total; assign the remainder to a customer's credit.")
	ErrOverpaid         = httpx.NewError(422, "overpaid", "A non-cash tender exceeds the amount due — take only what is owed.")
	ErrSerialsRequired  = httpx.NewError(422, "serials_required", "Serialized products need exactly one serial per unit.")
	ErrQuoteState       = httpx.NewError(409, "quote_state", "The quotation is not in a state that allows this action.")
	ErrAlreadyConverted = httpx.NewError(409, "already_converted", "That quotation was already converted to a sale.")
)
