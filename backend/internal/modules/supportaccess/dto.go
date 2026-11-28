package supportaccess

import (
	"net/http"
	"time"

	"mauzoretail/internal/core/httpx"
)

// ErrGrantNotFound hides grant existence from anyone without visibility.
var ErrGrantNotFound = httpx.NewError(http.StatusNotFound, "grant_not_found", "The support-access grant was not found.")

// ErrGrantNotOpenable rejects expired/revoked grants at open time.
var ErrGrantNotOpenable = httpx.NewError(http.StatusConflict, "grant_not_openable", "The support-access grant is expired or revoked.")

// CreateGrantRequest is POST /platform/support-access. TenantPublicID is the
// tenant's public id — internal ids never cross the API boundary.
type CreateGrantRequest struct {
	TenantPublicID string `json:"tenant"`
	Reason         string `json:"reason"`
	Minutes        int    `json:"minutes"`
}

// GrantResponse is one grant.
type GrantResponse struct {
	ID         string     `json:"id"`
	Tenant     string     `json:"tenant"` // tenant public id
	TenantName string     `json:"tenant_name"`
	Reason     string     `json:"reason"`
	GrantedAt  time.Time  `json:"granted_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	Live       bool       `json:"live"`
}

// OpenResponse is the result of POST /platform/support-access/{id}/open.
type OpenResponse struct {
	Token string        `json:"token"`
	Grant GrantResponse `json:"grant"`
}

func grantResponse(g GrantView) GrantResponse {
	return GrantResponse{
		ID:         g.PublicID,
		Tenant:     g.TenantPublicID,
		TenantName: g.TenantName,
		Reason:     g.Reason,
		GrantedAt:  g.GrantedAt,
		ExpiresAt:  g.ExpiresAt,
		RevokedAt:  g.RevokedAt,
		Live:       g.RevokedAt == nil && time.Now().Before(g.ExpiresAt),
	}
}
