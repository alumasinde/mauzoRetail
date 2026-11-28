package inventory

import coresettings "mauzoretail/internal/core/settings"

// SettingAllowNegativeStock gates whether movements may drive a balance
// below zero. Default (absent row) is blocked — the safe policy for stores
// that have never configured it.
const SettingAllowNegativeStock = "inventory.allow_negative_stock"

func init() {
	coresettings.RegisterSchema(SettingAllowNegativeStock, map[string]any{
		"type": "boolean"})
}
