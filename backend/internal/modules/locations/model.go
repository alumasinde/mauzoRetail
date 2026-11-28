// Package locations implements stock locations inside branches — shop floor,
// store, warehouse, damaged — used by inventory and transfers (guide.md §7).
package locations

import "time"

// Location types per guide.md §7.
const (
	TypeShopFloor = "shop_floor"
	TypeStore     = "store"
	TypeWarehouse = "warehouse"
	TypeDamaged   = "damaged"
)

// Location is one stock holding point under a branch.
type Location struct {
	ID        uint64    `db:"id"`
	TenantID  uint64    `db:"tenant_id"`
	BranchID  uint64    `db:"branch_id"`
	PublicID  string    `db:"public_id"`
	Code      string    `db:"code"`
	Name      string    `db:"name"`
	Type      string    `db:"type"`
	IsDefault bool      `db:"is_default"`
	Status    string    `db:"status"` // active | closed
	CreatedAt time.Time `db:"created_at"`

	BranchName string `db:"branch_name"` // joined, list only
}

// ValidType reports whether t is a known location type.
func ValidType(t string) bool {
	switch t {
	case TypeShopFloor, TypeStore, TypeWarehouse, TypeDamaged:
		return true
	}
	return false
}
