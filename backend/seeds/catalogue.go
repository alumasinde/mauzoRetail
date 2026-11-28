package seeds

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jmoiron/sqlx"

	"mauzoretail/internal/core/security"
)

// Catalogue seeds the reference data every environment needs: the 47 Kenyan
// counties, the business types with their default profile templates, and the
// subscription plans. All writes are idempotent upserts.
type Catalogue struct{}

// Name implements Seeder.
func (Catalogue) Name() string { return "catalogue" }

// Order runs before Foundation so tenant seeds can reference counties.
func (Catalogue) Order() int { return -10 }

// The 47 counties of Kenya, ISO 3166-2:KE order (KE-01 … KE-47).
var counties = [][2]string{
	{"01", "Mombasa"}, {"02", "Kwale"}, {"03", "Kilifi"}, {"04", "Tana River"},
	{"05", "Lamu"}, {"06", "Taita-Taveta"}, {"07", "Garissa"}, {"08", "Wajir"},
	{"09", "Mandera"}, {"10", "Marsabit"}, {"11", "Isiolo"}, {"12", "Meru"},
	{"13", "Tharaka-Nithi"}, {"14", "Embu"}, {"15", "Kitui"}, {"16", "Machakos"},
	{"17", "Makueni"}, {"18", "Nyandarua"}, {"19", "Nyeri"}, {"20", "Kirinyaga"},
	{"21", "Murang'a"}, {"22", "Kiambu"}, {"23", "Turkana"}, {"24", "West Pokot"},
	{"25", "Samburu"}, {"26", "Trans Nzoia"}, {"27", "Uasin Gishu"}, {"28", "Elgeyo-Marakwet"},
	{"29", "Nandi"}, {"30", "Baringo"}, {"31", "Laikipia"}, {"32", "Nakuru"},
	{"33", "Narok"}, {"34", "Kajiado"}, {"35", "Kericho"}, {"36", "Bomet"},
	{"37", "Kakamega"}, {"38", "Vihiga"}, {"39", "Bungoma"}, {"40", "Busia"},
	{"41", "Siaya"}, {"42", "Kisumu"}, {"43", "Homa Bay"}, {"44", "Migori"},
	{"45", "Kisii"}, {"46", "Nyamira"}, {"47", "Nairobi"},
}

// Sellable feature modules every retail tenant gets (platform-flow modules
// like onboarding/subscriptions/businesstypes are not listed — they are part
// of the flow itself, not tenant-switched features).
var retailModules = []string{
	"settings", "locations", "terminals", "catalog", "pricing", "inventory",
	"purchasing", "suppliers", "sales", "pos", "payments", "customers",
	"returns", "reports", "notifications", "mpesa", "etims",
}

func withMods(extra ...string) []string {
	return append(append([]string{}, retailModules...), extra...)
}

type seedType struct {
	code, name string
	sort       int
	profile    profileDef
}

type profileDef struct {
	Modules    []string       `json:"modules"`
	Categories []string       `json:"categories"`
	Settings   map[string]any `json:"settings"`
	Receipt    string         `json:"receipt_template"`
	PosLayout  map[string]any `json:"pos_layout"`
}

var seedTypes = []seedType{
	{code: "clothing", name: "Clothing & Fashion", sort: 10, profile: profileDef{
		Receipt:    "retail",
		Modules:    withMods("clothing"),
		Categories: []string{"Men", "Women", "Kids", "Shoes", "Accessories", "Uniforms"},
		Settings: map[string]any{
			"payments.methods":       []string{"cash", "card", "mpesa"},
			"tax.prices_include_vat": true,
			"tax.default_rate":       16,
			"receipt.paper_width":    80,
		},
		PosLayout: map[string]any{"grid_columns": 4, "show_images": true, "numpad": true},
	}},
	{code: "hardware", name: "Hardware & Construction", sort: 20, profile: profileDef{
		Receipt:    "retail",
		Modules:    withMods("hardware"),
		Categories: []string{"Tools", "Building Materials", "Plumbing", "Electrical", "Paint", "Fasteners"},
		Settings: map[string]any{
			"payments.methods":       []string{"cash", "card", "mpesa", "credit"},
			"tax.prices_include_vat": true,
			"tax.default_rate":       16,
			"receipt.paper_width":    80,
		},
		PosLayout: map[string]any{"grid_columns": 4, "fractional_qty": true},
	}},
	{code: "electronics", name: "Electronics & Appliances", sort: 30, profile: profileDef{
		Receipt:    "retail",
		Modules:    withMods("electronics"),
		Categories: []string{"Phones", "Computers", "TV & Audio", "Accessories", "Appliances"},
		Settings: map[string]any{
			"payments.methods":       []string{"cash", "card", "mpesa", "credit"},
			"tax.prices_include_vat": true,
			"tax.default_rate":       16,
			"receipt.paper_width":    80,
		},
		PosLayout: map[string]any{"grid_columns": 4, "serial_prompt": true},
	}},
	{code: "custom", name: "Other / Custom", sort: 90, profile: profileDef{
		Receipt:    "retail",
		Modules:    retailModules,
		Categories: []string{"General"},
		Settings: map[string]any{
			"payments.methods":       []string{"cash", "mpesa"},
			"tax.prices_include_vat": true,
			"tax.default_rate":       16,
			"receipt.paper_width":    80,
		},
		PosLayout: map[string]any{"grid_columns": 4},
	}},
}

type seedPlan struct {
	name     string
	desc     string
	price    string
	interval string
	modules  []string
	branches *int
	users    *int
	sort     int
}

func intPtr(n int) *int { return &n }

var seedPlans = []seedPlan{
	{name: "Starter", desc: "One shop, one till — the essentials to sell and take M-Pesa.",
		price: "1500", interval: "monthly", sort: 10,
		branches: intPtr(1), users: intPtr(10),
		modules: append(append([]string{}, retailModules...), "clothing", "hardware", "electronics")},
	{name: "Business", desc: "Multi-branch stock control, finance and approvals.",
		price: "4900", interval: "monthly", sort: 20,
		branches: intPtr(10), users: intPtr(75),
		modules: append(withMods("clothing", "hardware", "electronics"), "finance", "sync", "approvals")},
	{name: "Enterprise", desc: "Unlimited branches, API access, SSO and export.",
		price: "14900", interval: "monthly", sort: 30,
		modules: append(withMods("clothing", "hardware", "electronics"),
			"finance", "sync", "approvals", "sso", "integrations", "accountingexport", "privacy")},
}

// Seed upserts counties, business types + profiles and plans.
func (Catalogue) Seed(ctx context.Context, conn *sqlx.DB) error {
	for _, c := range counties {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO counties (code, name) VALUES (?, ?)
			 ON DUPLICATE KEY UPDATE name = VALUES(name)`, c[0], c[1]); err != nil {
			return fmt.Errorf("county %s: %w", c[1], err)
		}
	}
	for _, t := range seedTypes {
		res, err := conn.ExecContext(ctx,
			`INSERT INTO business_types (code, name, sort) VALUES (?, ?, ?)
			 ON DUPLICATE KEY UPDATE name = VALUES(name), sort = VALUES(sort)`,
			t.code, t.name, t.sort)
		if err != nil {
			return fmt.Errorf("business type %s: %w", t.code, err)
		}
		typeID, _ := res.LastInsertId()
		if typeID == 0 { // ON DUPLICATE path — fetch the real id
			if err := conn.GetContext(ctx, &typeID,
				`SELECT id FROM business_types WHERE code = ?`, t.code); err != nil {
				return fmt.Errorf("business type %s id: %w", t.code, err)
			}
		}
		def, err := json.Marshal(t.profile)
		if err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO business_profiles (public_id, business_type_id, name, is_default, definition)
			 VALUES (?, ?, ?, 1, ?)
			 ON DUPLICATE KEY UPDATE definition = VALUES(definition), is_default = 1`,
			security.NewPublicID(), typeID, t.name+" (default)", def); err != nil {
			return fmt.Errorf("profile %s: %w", t.code, err)
		}
	}
	for _, p := range seedPlans {
		mods, err := json.Marshal(p.modules)
		if err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO plans (public_id, name, description, price_kes, billing_interval, modules, max_branches, max_users, is_active, sort)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?)
			 ON DUPLICATE KEY UPDATE description = VALUES(description), price_kes = VALUES(price_kes),
			     modules = VALUES(modules), max_branches = VALUES(max_branches), max_users = VALUES(max_users), sort = VALUES(sort)`,
			security.NewPublicID(), p.name, p.desc, p.price, p.interval, mods,
			p.branches, p.users, p.sort); err != nil {
			return fmt.Errorf("plan %s: %w", p.name, err)
		}
	}
	return nil
}

func init() { Register(Catalogue{}) }
