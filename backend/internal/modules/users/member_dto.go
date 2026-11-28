package users

import (
	"time"

	"mauzoretail/pkg/names"
)

// InviteRequest is the POST /t/users/invitations body.
type InviteRequest struct {
	Email      string `json:"email"`
	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	LastName   string `json:"last_name"`
	Role       string `json:"role"`
}

// AcceptInviteRequest is the POST /t/auth/invitations/accept body.
type AcceptInviteRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

// SetMemberRoleRequest is the PATCH /t/users/{id}/role body.
type SetMemberRoleRequest struct {
	Role string `json:"role"`
}

// MemberResponse is one staff row.
type MemberResponse struct {
	ID          string     `json:"id"` // membership id (internal op key)
	UserID      string     `json:"user_id"`
	Name        string     `json:"name"`
	FirstName   string     `json:"first_name"`
	MiddleName  string     `json:"middle_name,omitempty"`
	LastName    string     `json:"last_name"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone,omitempty"`
	Role        string     `json:"role"`
	IsOwner     bool       `json:"is_owner"`
	AllBranches bool       `json:"all_branches"`
	BranchIDs   []string   `json:"branch_ids,omitempty"`
	GroupIDs    []string   `json:"group_ids,omitempty"`
	Status      string     `json:"status"`
	JoinedAt    *time.Time `json:"joined_at,omitempty"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

func toMemberResponse(m MemberView) MemberResponse {
	middle := ""
	if m.MiddleName != nil {
		middle = *m.MiddleName
	}
	phone := ""
	if m.Phone != nil {
		phone = *m.Phone
	}
	return MemberResponse{
		ID:          m.PublicID,
		UserID:      m.PublicID,
		Name:        m.DisplayName(),
		FirstName:   m.FirstName,
		MiddleName:  middle,
		LastName:    m.LastName,
		Email:       m.Email,
		Phone:       phone,
		Role:        m.Role,
		IsOwner:     m.IsOwner,
		AllBranches: m.AllBranches,
		BranchIDs:   m.BranchIDs,
		GroupIDs:    m.GroupIDs,
		Status:      memberStatus(m),
		JoinedAt:    m.JoinedAt,
		LastLoginAt: m.LastLoginAt,
	}
}

// memberStatus reflects membership status, falling back to the user status.
func memberStatus(m MemberView) string {
	if m.UserStatus != StatusActive {
		return m.UserStatus
	}
	return m.Status
}

// InvitationResponse is one staff invitation.
type InvitationResponse struct {
	ID         string     `json:"id"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	Role       string     `json:"role"`
	Status     string     `json:"status"` // pending | accepted | revoked | expired
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

func toInvitationResponse(inv Invitation) InvitationResponse {
	status := "pending"
	switch {
	case inv.AcceptedAt != nil:
		status = "accepted"
	case inv.RevokedAt != nil:
		status = "revoked"
	case time.Now().After(inv.ExpiresAt):
		status = "expired"
	}
	middle := ""
	if inv.MiddleName != nil {
		middle = *inv.MiddleName
	}
	return InvitationResponse{
		ID:         inv.PublicID,
		Email:      inv.Email,
		Name:       names.MustNormalise(inv.FirstName, middle, inv.LastName).Display(),
		Role:       inv.Role,
		Status:     status,
		ExpiresAt:  inv.ExpiresAt,
		AcceptedAt: inv.AcceptedAt,
		CreatedAt:  inv.CreatedAt,
	}
}

// InvitePreviewResponse is the public accept page data.
type InvitePreviewResponse struct {
	Email  string `json:"email"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	Tenant string `json:"tenant"`
}
