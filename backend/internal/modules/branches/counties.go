package branches

import (
	"context"
	"net/http"

	"mauzoretail/internal/core/httpx"
)

// County is one row of the seeded 47-county reference table — branches and
// (later) customers resolve names against it; never tenant-scoped.
type County struct {
	ID   uint64 `db:"id" json:"id"`
	Code string `db:"code" json:"code"`
	Name string `db:"name" json:"name"`
}

// ListCounties returns all 47 counties in ISO 3166-2:KE order.
func (r *Repo) ListCounties(ctx context.Context) ([]County, error) {
	var out []County
	err := r.db.SelectContext(ctx, &out,
		`SELECT id, code, name FROM counties ORDER BY code`)
	return out, err
}

// Counties handles GET /t/counties — reference data, no permission needed.
func (h *Handler) Counties(w http.ResponseWriter, r *http.Request) {
	cs, err := h.svc.repo.ListCounties(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.OK(w, cs)
}
