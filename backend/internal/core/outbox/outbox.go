// Package outbox is the durable event queue. Writers emit inside the business
// transaction (an event is never lost because the row and the event commit or
// roll back together); the notifications worker (Phase 14) drains pending rows.
package outbox

import (
	"context"
	"encoding/json"

	"mauzoretail/internal/core/db"
)

// Event kinds emitted by modules.
const (
	KindSaleCompleted = "sale.completed"
)

// Emit inserts one pending event inside q's transaction (or pool). Errors
// propagate — an event that cannot be written rolls the business op back,
// which is correct: the outbox is part of the write, not an afterthought.
func Emit(ctx context.Context, q db.Querier, tenantID uint64, kind string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx,
		`INSERT INTO outbox_events (tenant_id, kind, payload) VALUES (?, ?, ?)`,
		tenantID, kind, body)
	return err
}
