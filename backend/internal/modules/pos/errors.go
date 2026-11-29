package pos

import "mauzoretail/internal/core/httpx"

// POS errors.
var (
	ErrNotFound      = httpx.NewError(404, "session_not_found", "Cash session not found.")
	ErrNoSession     = httpx.NewError(404, "no_open_session", "No open cash session on this terminal.")
	ErrBadState      = httpx.NewError(409, "bad_state", "The session is not in a state that allows this action.")
	ErrSessionOpen   = httpx.NewError(409, "session_open", "This terminal already has an open session.")
	ErrTerminal      = httpx.NewError(404, "terminal_not_found", "Terminal not found.")
	ErrTerminalState = httpx.NewError(409, "terminal_state", "That terminal is not active.")
	ErrBranchAccess  = httpx.NewError(403, "branch_denied", "You do not have access to this branch.")
	ErrCashOutLimit  = httpx.NewError(403, "cash_out_limit", "That amount exceeds your role's cash-out limit.")
	ErrPermDenied    = httpx.NewError(403, "permission_denied", "You do not have permission for this POS action.")
	ErrBadKind       = httpx.NewError(422, "bad_kind", "Movement kind must be pay_in, pay_out or pickup.")
	ErrBadAmount     = httpx.NewError(422, "amount_invalid", "Amount must be a positive decimal.")
	ErrFloatNegative = httpx.NewError(422, "float_invalid", "Float cannot be negative.")
)
