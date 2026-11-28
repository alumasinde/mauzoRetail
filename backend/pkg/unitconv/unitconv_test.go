package unitconv_test

import (
	"testing"

	"github.com/shopspring/decimal"

	"mauzoretail/pkg/unitconv"
)

func u(kind, factor string) unitconv.Unit {
	f, _ := decimal.NewFromString(factor)
	return unitconv.Unit{Kind: kind, Factor: f}
}

func TestConvert(t *testing.T) {
	g, kg := u("mass", "0.001"), u("mass", "1")
	// 2500 g = 2.5 kg
	got, err := unitconv.Convert(decimal.NewFromInt(2500), g, kg)
	if err != nil || !got.Equal(decimal.NewFromFloat(2.5)) {
		t.Fatalf("2500g -> kg = %v, err %v", got, err)
	}
	// 3 dozen = 36 pieces
	dozen, pc := u("count", "12"), u("count", "1")
	got, err = unitconv.Convert(decimal.NewFromInt(3), dozen, pc)
	if err != nil || !got.Equal(decimal.NewFromInt(36)) {
		t.Fatalf("3 dozen -> pc = %v, err %v", got, err)
	}
	// Cross-kind rejected.
	if _, err := unitconv.Convert(decimal.NewFromInt(1), kg, pc); err == nil {
		t.Fatal("mass -> count should fail")
	}
	// Non-positive factor rejected.
	bad := u("mass", "0")
	if _, err := unitconv.Convert(decimal.NewFromInt(1), bad, kg); err == nil {
		t.Fatal("zero factor should fail")
	}
}
