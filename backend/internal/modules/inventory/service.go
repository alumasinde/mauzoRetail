package inventory

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"mauzoretail/internal/core/db"
	"mauzoretail/internal/core/httpx"
	"mauzoretail/internal/core/identity"
	coresettings "mauzoretail/internal/core/settings"
	"mauzoretail/internal/modules/catalog"
)

// Products is the slice of the catalog service inventory needs: resolve a
// product (with variants) to internal ids and check it can hold stock.
type Products interface {
	Get(ctx context.Context, tenantID uint64, publicID string) (catalog.Product, error)
}

// Branches resolves branch public ids to internal ids within a tenant.
type Branches interface {
	BranchByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error)
}

// Service implements the stock ledger and its documents.
type Service struct {
	conn     *sqlx.DB
	repo     *Repo
	docs     *DocsRepo
	products Products
	branches Branches
	settings *coresettings.Store // tenant policies (negative stock)
}

// NewService wires the inventory service.
func NewService(conn *sqlx.DB, repo *Repo, docs *DocsRepo, products Products, branches Branches,
	settings *coresettings.Store) *Service {
	return &Service{conn: conn, repo: repo, docs: docs, products: products, branches: branches,
		settings: settings}
}

// ---- locations (read-only; the locations module owns CRUD) --------------------

// Locations lists a branch's active locations.
func (s *Service) Locations(ctx context.Context, actor identity.Actor, branchPub string) ([]Location, error) {
	branchID, err := s.branch(ctx, actor, branchPub)
	if err != nil {
		return nil, err
	}
	return s.repo.Locations(ctx, actor.TenantID, branchID)
}

// ---- stock line resolution ----------------------------------------------------

// stockLine is one resolved item ready to post.
type stockLine struct {
	location Location
	product  catalog.Product
	variant  catalog.Variant
	hasVar   bool
	batchID  uint64
	qty      decimal.Decimal
	cost     *decimal.Decimal
	serials  []SerialInput
}

// SerialInput identifies one physical unit of a serialized product.
type SerialInput struct {
	SerialNo string `json:"serial_no,omitempty"`
	IMEI1    string `json:"imei1,omitempty"`
	IMEI2    string `json:"imei2,omitempty"`
}

// LineRequest is one inbound stock line (receive/wastage share the shape).
type LineRequest struct {
	ProductID  string        `json:"product_id"`            // public id
	VariantID  string        `json:"variant_id,omitempty"`  // public id, optional
	LocationID string        `json:"location_id,omitempty"` // public id, optional → default location
	BatchNo    string        `json:"batch_no,omitempty"`    // optional; creates/links a batch
	Expiry     *string       `json:"expiry,omitempty"`      // YYYY-MM-DD, used with BatchNo
	Qty        string        `json:"qty"`                   // positive decimal
	UnitCost   *string       `json:"unit_cost,omitempty"`   // optional cost basis
	Serials    []SerialInput `json:"serials,omitempty"`     // serialized products: one per unit
}

// resolveLines validates item rows: stocked products, same-branch locations,
// variant and batch ownership. Quantities must parse positive.
func (s *Service) resolveLines(ctx context.Context, q db.Querier, tenantID, branchID uint64, items []LineRequest) ([]stockLine, error) {
	if len(items) == 0 {
		return nil, ErrNoItems
	}
	out := make([]stockLine, 0, len(items))
	for i, in := range items {
		var line stockLine
		field := func(f string) *httpx.Error {
			return httpx.ErrValidation.WithDetails(map[string]any{
				"items." + strconv.Itoa(i) + "." + f: "required or invalid",
			})
		}
		p, err := s.products.Get(ctx, tenantID, in.ProductID)
		if err != nil {
			return nil, field("product_id")
		}
		if p.Kind == catalog.KindService || !p.TrackStock {
			return nil, ErrNotStocked
		}
		line.product = p
		if in.VariantID != "" {
			found := false
			for _, v := range p.Variants {
				if v.PublicID == in.VariantID {
					line.variant, line.hasVar, found = v, true, true
					break
				}
			}
			if !found {
				return nil, field("variant_id")
			}
		}
		qty, err := decimal.NewFromString(in.Qty)
		if err != nil || qty.LessThanOrEqual(decimal.Zero) {
			return nil, field("qty")
		}
		line.qty = qty
		if err := checkSerials(p, in.Serials); err != nil {
			return nil, err
		}
		line.serials = in.Serials
		if in.UnitCost != nil {
			c, err := decimal.NewFromString(*in.UnitCost)
			if err != nil || c.LessThan(decimal.Zero) {
				return nil, field("unit_cost")
			}
			line.cost = &c
		}
		line.location, err = s.locationOrDefault(ctx, q, tenantID, branchID, in.LocationID)
		if err != nil {
			return nil, err
		}
		if in.BatchNo != "" {
			b := Batch{TenantID: tenantID, ProductID: p.ID, BatchNo: in.BatchNo}
			if line.hasVar {
				b.VariantID = line.variant.ID
			}
			if in.Expiry != nil {
				t, err := time.Parse("2006-01-02", *in.Expiry)
				if err != nil {
					return nil, field("expiry")
				}
				b.ExpiryDate = &t
			}
			if err := s.repo.UpsertBatch(ctx, q, &b); err != nil {
				return nil, err
			}
			line.batchID = b.ID
		}
		out = append(out, line)
	}
	return out, nil
}

// checkSerials validates serial entries: only serialized products take them,
// and every unit needs at least a serial number or primary IMEI.
func checkSerials(p catalog.Product, serials []SerialInput) error {
	if len(serials) == 0 {
		return nil
	}
	if p.TrackingMode != catalog.TrackSerialized {
		return ErrSerialsForbidden
	}
	for _, s := range serials {
		if s.SerialNo == "" && s.IMEI1 == "" {
			return ErrSerialsRequired
		}
	}
	return nil
}

func (s *Service) locationOrDefault(ctx context.Context, q db.Querier, tenantID, branchID uint64, pub string) (Location, error) {
	if pub == "" {
		return s.repo.DefaultLocation(ctx, q, tenantID, branchID)
	}
	return s.repo.LocationByPublicID(ctx, tenantID, branchID, pub)
}

// LocationByPublicID resolves a location for callers posting through
// PostStockInTx that also need the internal id on their own item rows
// (purchasing receipts/returns); an empty pub resolves the branch default.
func (s *Service) LocationByPublicID(ctx context.Context, tenantID, branchID uint64, pub string) (Location, error) {
	return s.locationOrDefault(ctx, s.conn, tenantID, branchID, pub)
}

// post appends ledger rows and updates balances in one transaction. All stock
// changes — receive, wastage, documents — funnel through here. Deadlocks and
// lock-wait timeouts are retried as whole units.
func (s *Service) post(ctx context.Context, tenantID, actorID uint64, kind, refType, refID, reason, note string, lines []stockLine, sign int) error {
	return db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		return s.postInTx(ctx, tx, tenantID, actorID, kind, refType, refID, reason, note, lines, sign)
	})
}

// PostStockInTx resolves item rows and posts ledger movements inside a
// caller-owned transaction — the sales module decrements stock atomically
// with the sale row this way. sign < 0 decrements (sale/wastage), > 0
// increments (receive/return restock).
func (s *Service) PostStockInTx(ctx context.Context, tx *sqlx.Tx, tenantID, actorID, branchID uint64,
	kind, refType, refID, reason, note string, items []LineRequest, sign int) error {
	lines, err := s.resolveLines(ctx, tx, tenantID, branchID, items)
	if err != nil {
		return err
	}
	return s.postInTx(ctx, tx, tenantID, actorID, kind, refType, refID, reason, note, lines, sign)
}

// postInTx is the transaction body of post: movements + balances.
func (s *Service) postInTx(ctx context.Context, tx *sqlx.Tx, tenantID, actorID uint64,
	kind, refType, refID, reason, note string, lines []stockLine, sign int) error {
	{
		movs := make([]Movement, 0, len(lines))
		for _, l := range lines {
			qty := l.qty
			if sign < 0 {
				qty = qty.Neg()
			}
			m := Movement{
				TenantID: tenantID, BranchID: l.location.BranchID, LocationID: l.location.ID,
				ProductID: l.product.ID, Qty: qty, Kind: kind, ActorID: &actorID,
			}
			if l.hasVar {
				m.VariantID = l.variant.ID
			}
			m.BatchID = l.batchID
			if sign > 0 {
				m.UnitCost = l.cost // inbound moves carry cost for valuation
			}
			setOpt(&m.RefType, refType)
			setOpt(&m.RefPublicID, refID)
			setOpt(&m.Reason, reason)
			setOpt(&m.Note, note)
			movs = append(movs, m)
		}
		expanded, err := s.allocateBatches(ctx, tx, tenantID, movs)
		if err != nil {
			return err
		}
		if err := s.checkNegative(ctx, tx, tenantID, expanded); err != nil {
			return err
		}
		if err := s.repo.InsertMovements(ctx, tx, expanded); err != nil {
			return err
		}
		for _, m := range expanded {
			if err := s.repo.AddBalance(ctx, tx, m); err != nil {
				return err
			}
		}
		if sign > 0 {
			if err := s.insertSerials(ctx, tx, tenantID, kind, refID, lines); err != nil {
				return err
			}
		}
		return nil
	}
}

// checkNegative enforces the negative-stock policy on outbound movements: when
// the tenant hasn't opted in, every row is verified against its FOR UPDATE
// balance row. Called from postInTx and docs postOne so every stock-changing
// path is covered.
func (s *Service) checkNegative(ctx context.Context, tx *sqlx.Tx, tenantID uint64, movs []Movement) error {
	allowNeg, err := s.allowNegative(ctx, tx, tenantID)
	if err != nil {
		return err
	}
	if allowNeg {
		return nil
	}
	for _, m := range movs {
		if m.Qty.Sign() >= 0 {
			continue
		}
		cur, err := s.repo.LockBalanceQty(ctx, tx, m)
		if err != nil {
			return err
		}
		if cur.Add(m.Qty).IsNegative() {
			return ErrNegativeStock
		}
	}
	return nil
}

// allowNegative reads the tenant's negative-stock policy (default: blocked).
func (s *Service) allowNegative(ctx context.Context, q db.Querier, tenantID uint64) (bool, error) {
	e, err := s.settings.WithQuerier(q).Get(ctx, tenantID, SettingAllowNegativeStock)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var v bool
	if err := json.Unmarshal(e.Value, &v); err != nil {
		return false, nil
	}
	return v, nil
}

// insertSerials registers received units of serialized products: one row per
// unit, and the count must equal the received quantity.
func (s *Service) insertSerials(ctx context.Context, tx *sqlx.Tx, tenantID uint64, kind, refID string, lines []stockLine) error {
	if kind != MoveReceive && kind != MoveTransferIn && kind != MoveReturn {
		return nil
	}
	var rows []Serial
	for _, l := range lines {
		if l.product.TrackingMode != catalog.TrackSerialized {
			continue
		}
		if !l.qty.IsInteger() || int(l.qty.IntPart()) != len(l.serials) {
			return ErrSerialsRequired
		}
		for _, in := range l.serials {
			sr := Serial{
				TenantID: tenantID, BranchID: l.location.BranchID, LocationID: l.location.ID,
				ProductID: l.product.ID, VariantID: l.variantID(), Status: SerialInStock,
			}
			if in.SerialNo != "" {
				sr.SerialNo = ptr(in.SerialNo)
			}
			if in.IMEI1 != "" {
				sr.IMEI1 = ptr(in.IMEI1)
			}
			if in.IMEI2 != "" {
				sr.IMEI2 = ptr(in.IMEI2)
			}
			if kind != "" && refID != "" {
				sr.RefType = ptr(kind)
				sr.RefPublicID = ptr(refID)
			}
			rows = append(rows, sr)
		}
	}
	return s.repo.InsertSerials(ctx, tx, rows)
}

// allocateBatches splits outbound movements that carry no batch across the
// product's batches FEFO (earliest expiry first, NULLs last), so stock never
// goes negative on a phantom non-batch row while batches hold the units.
// Whatever batches can't cover stays on batch 0 (unbatched stock).
func (s *Service) allocateBatches(ctx context.Context, q db.Querier, tenantID uint64, movs []Movement) ([]Movement, error) {
	out := make([]Movement, 0, len(movs))
	for _, m := range movs {
		if m.Qty.Sign() >= 0 || m.BatchID != 0 {
			out = append(out, m)
			continue
		}
		rows, err := s.repo.BatchBalances(ctx, q, tenantID, m.LocationID, m.ProductID, m.VariantID)
		if err != nil {
			return nil, err
		}
		remaining := m.Qty.Abs()
		for _, b := range rows {
			if !remaining.IsPositive() {
				break
			}
			take := decimal.Min(remaining, b.Qty)
			split := m
			split.BatchID = b.BatchID
			split.Qty = take.Neg()
			out = append(out, split)
			remaining = remaining.Sub(take)
		}
		if remaining.IsPositive() {
			m.Qty = remaining.Neg()
			out = append(out, m)
		}
	}
	return out, nil
}

func setOpt(dst **string, v string) {
	if v != "" {
		*dst = &v
	}
}

// ---- receive & wastage ---------------------------------------------------------

// Receive posts 'receive' movements (incoming stock, optional cost/batch).
// Serialized products must name every unit via serials.
func (s *Service) Receive(ctx context.Context, actor identity.Actor, branchPub string, items []LineRequest, note string) error {
	branchID, err := s.branch(ctx, actor, branchPub)
	if err != nil {
		return err
	}
	lines, err := s.resolveLines(ctx, s.conn, actor.TenantID, branchID, items)
	if err != nil {
		return err
	}
	for _, l := range lines {
		if l.product.TrackingMode == catalog.TrackSerialized &&
			(!l.qty.IsInteger() || int(l.qty.IntPart()) != len(l.serials)) {
			return ErrSerialsRequired
		}
	}
	return s.post(ctx, actor.TenantID, actor.ID, MoveReceive, "receive", "", "", note, lines, +1)
}

// Wastage posts 'waste' movements (stock leaving without a sale). The
// reason is reported on each movement row; the allowed set is small so
// reports can group by cause.
func (s *Service) Wastage(ctx context.Context, actor identity.Actor, branchPub, reason string, items []LineRequest, note string) error {
	if !slices.Contains(WastageReasons, reason) {
		return ErrBadReason
	}
	branchID, err := s.branch(ctx, actor, branchPub)
	if err != nil {
		return err
	}
	lines, err := s.resolveLines(ctx, s.conn, actor.TenantID, branchID, items)
	if err != nil {
		return err
	}
	return s.post(ctx, actor.TenantID, actor.ID, MoveWaste, "wastage", "", reason, note, lines, -1)
}

// ---- reads -------------------------------------------------------------------

// Balances returns current stock per the filter.
func (s *Service) Balances(ctx context.Context, actor identity.Actor, f BalanceFilter, pg httpx.Page) ([]Balance, int, error) {
	if f.BranchID != 0 && !actor.CanAccessBranch(f.BranchID) {
		return nil, 0, ErrBranchAccess
	}
	return s.repo.Balances(ctx, actor.TenantID, f, pg)
}

// Movements returns the ledger, newest first.
func (s *Service) Movements(ctx context.Context, actor identity.Actor, f MovementFilter, pg httpx.Page) ([]Movement, int, error) {
	if f.BranchID != 0 && !actor.CanAccessBranch(f.BranchID) {
		return nil, 0, ErrBranchAccess
	}
	return s.repo.Movements(ctx, actor.TenantID, f, pg)
}

// Batches lists a product's batches.
func (s *Service) Batches(ctx context.Context, tenantID, productID uint64) ([]Batch, error) {
	return s.repo.Batches(ctx, tenantID, productID)
}

// Expiring lists soon-to-expire stock.
func (s *Service) Expiring(ctx context.Context, tenantID uint64, days int) ([]ExpiringRow, error) {
	return s.repo.Expiring(ctx, tenantID, days)
}

// Valuations returns stock value per branch at weighted average cost.
func (s *Service) Valuations(ctx context.Context, tenantID uint64) ([]Valuation, error) {
	return s.repo.Valuations(ctx, tenantID)
}

// Reorders lists thresholds with current stock for a branch (levels
// themselves are written by the catalog module).
func (s *Service) Reorders(ctx context.Context, tenantID, branchID uint64) ([]ReorderRow, error) {
	return s.repo.ReorderRows(ctx, tenantID, branchID)
}

// ---- serials ------------------------------------------------------------

// Serials lists serialized units.
func (s *Service) Serials(ctx context.Context, actor identity.Actor, f SerialFilter, pg httpx.Page) ([]Serial, int, error) {
	if f.BranchID != 0 && !actor.CanAccessBranch(f.BranchID) {
		return nil, 0, ErrBranchAccess
	}
	return s.repo.Serials(ctx, actor.TenantID, f, pg)
}

// LookupSerial resolves a scanned serial number or IMEI to a unit.
func (s *Service) LookupSerial(ctx context.Context, actor identity.Actor, code string) (Serial, error) {
	sr, err := s.repo.LookupSerial(ctx, actor.TenantID, code)
	if err != nil {
		return sr, err
	}
	if !actor.CanAccessBranch(sr.BranchID) {
		return sr, ErrBranchAccess
	}
	return sr, nil
}

// ---- POS seams ----------------------------------------------------------------

// SellSerialsInTx resolves scanned codes to physical units at branchID, locks
// each row, verifies it is in stock at that branch and marks it sold — all
// inside the caller's transaction (the sale and the serial flip commit or
// roll back together). Returns the locked units for sale_item_serials rows.
func (s *Service) SellSerialsInTx(ctx context.Context, tx *sqlx.Tx, tenantID, branchID uint64,
	codes []string, refPublicID string) ([]Serial, error) {
	out := make([]Serial, 0, len(codes))
	for _, code := range codes {
		sr, err := s.repo.SerialByCodeForUpdate(ctx, tx, tenantID, code)
		if err != nil {
			return nil, err
		}
		if sr.BranchID != branchID || sr.Status != SerialInStock {
			return nil, ErrSerialNotInStock
		}
		if err := s.repo.MarkSerialSold(ctx, tx, sr.ID, "sale", refPublicID); err != nil {
			return nil, err
		}
		out = append(out, sr)
	}
	return out, nil
}

// ReturnSerialsInTx returns units sold by refPublicID to stock inside the
// caller's transaction — the compensating half of SellSerialsInTx on a sale
// void. A unit sold by another document fails the whole call.
func (s *Service) ReturnSerialsInTx(ctx context.Context, tx *sqlx.Tx, serialIDs []uint64, refPublicID string) error {
	for _, id := range serialIDs {
		if err := s.repo.MarkSerialInStock(ctx, tx, id, refPublicID); err != nil {
			return err
		}
	}
	return nil
}

// AvailableQty reports sellable stock (on hand − reserved) for a product at a
// branch. Public ids resolve to internal ids here so POS stays public-only.
func (s *Service) AvailableQty(ctx context.Context, tenantID, branchID uint64, productPub, variantPub string) (decimal.Decimal, error) {
	p, err := s.products.Get(ctx, tenantID, productPub)
	if err != nil {
		return decimal.Zero, err
	}
	var variantID uint64
	if variantPub != "" {
		for _, v := range p.Variants {
			if v.PublicID == variantPub {
				variantID = v.ID
				break
			}
		}
		if variantID == 0 {
			return decimal.Zero, httpx.ErrValidation.WithDetails(map[string]any{"variant_id": "unknown variant"})
		}
	}
	return s.repo.AvailableQty(ctx, s.conn, tenantID, branchID, p.ID, variantID)
}

// ---- reservations -----------------------------------------------------------

// Reserve commits on-hand stock to an order or terminal allocation —
// reserved units stay in qty but stop being sellable.
func (s *Service) Reserve(ctx context.Context, actor identity.Actor, branchPub string, items []LineRequest, note string) error {
	return s.reserve(ctx, actor, branchPub, items, note, +1)
}

// Release returns reserved stock to sellable.
func (s *Service) Release(ctx context.Context, actor identity.Actor, branchPub string, items []LineRequest, note string) error {
	return s.reserve(ctx, actor, branchPub, items, note, -1)
}

func (s *Service) reserve(ctx context.Context, actor identity.Actor, branchPub string, items []LineRequest, note string, sign int) error {
	branchID, err := s.branch(ctx, actor, branchPub)
	if err != nil {
		return err
	}
	lines, err := s.resolveLines(ctx, s.conn, actor.TenantID, branchID, items)
	if err != nil {
		return err
	}
	kind := MoveReserve
	if sign < 0 {
		kind = MoveRelease
	}
	return db.WithTxRetry(ctx, s.conn, 3, func(tx *sqlx.Tx) error {
		for _, l := range lines {
			delta := l.qty
			if sign < 0 {
				delta = delta.Neg()
			}
			if err := s.repo.AddReserved(ctx, tx, tenantKey(l, actor.TenantID), delta); err != nil {
				return err
			}
			m := Movement{
				TenantID: actor.TenantID, BranchID: branchID, LocationID: l.location.ID,
				ProductID: l.product.ID, VariantID: l.variantID(), BatchID: l.batchID,
				Qty: l.qty, Kind: kind, RefType: ptr("reservation"), ActorID: &actor.ID,
			}
			setOpt(&m.Note, note)
			if err := s.repo.InsertMovements(ctx, tx, []Movement{m}); err != nil {
				return err
			}
		}
		return nil
	})
}

func tenantKey(l stockLine, tenantID uint64) Movement {
	return Movement{TenantID: tenantID, LocationID: l.location.ID,
		ProductID: l.product.ID, VariantID: l.variantID(), BatchID: l.batchID}
}

// ---- shared helpers -------------------------------------------------------------

// branch resolves a public id and enforces the actor's branch access.
func (s *Service) branch(ctx context.Context, actor identity.Actor, pub string) (uint64, error) {
	id, err := s.branches.BranchByPublicID(ctx, actor.TenantID, pub)
	if err != nil {
		return 0, err
	}
	if !actor.CanAccessBranch(id) {
		return 0, ErrBranchAccess
	}
	return id, nil
}
