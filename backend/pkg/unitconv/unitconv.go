// Package unitconv converts quantities between units of measure that share a
// kind. Units carry a factor-to-base (see the units table): qty in the kind's
// base unit = qty * factor. Conversions are exact decimal arithmetic — no
// float rounding — because stock ledgers must balance to the last milligram.
package unitconv

import (
	"fmt"

	"github.com/shopspring/decimal"
)

// Unit is the minimum unitconv needs to know about a unit of measure.
type Unit struct {
	Kind   string
	Factor decimal.Decimal // multiplier to the kind's base unit; 1 for the base itself
}

// Convert returns qty expressed in `to`, given it was measured in `from`.
// The two units must share a Kind; converting across kinds is meaningless
// (grams → metres) and returns an error. A nil or non-positive factor is a
// data error and is rejected.
func Convert(qty decimal.Decimal, from, to Unit) (decimal.Decimal, error) {
	if from.Kind == "" || from.Kind != to.Kind {
		return decimal.Zero, fmt.Errorf("unitconv: cannot convert %q to %q", from.Kind, to.Kind)
	}
	if !from.Factor.IsPositive() || !to.Factor.IsPositive() {
		return decimal.Zero, fmt.Errorf("unitconv: unit factors must be positive")
	}
	return ToBase(qty, from).Div(to.Factor), nil
}

// ToBase expresses qty in the kind's base unit.
func ToBase(qty decimal.Decimal, u Unit) decimal.Decimal { return qty.Mul(u.Factor) }

// FromBase expresses a base-unit quantity in u.
func FromBase(baseQty decimal.Decimal, u Unit) (decimal.Decimal, error) {
	if !u.Factor.IsPositive() {
		return decimal.Zero, fmt.Errorf("unitconv: unit factor must be positive")
	}
	return baseQty.Div(u.Factor), nil
}
