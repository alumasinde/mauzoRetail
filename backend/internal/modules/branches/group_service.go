package branches

import (
	"context"
	"strings"

	"mauzoretail/internal/core/httpx"
)

// GroupInput is a group create/update.
type GroupInput struct {
	Name      string   `json:"name"`
	BranchIDs []string `json:"branch_ids"` // branch public ids
}

// GroupResponse is the API view of a group.
type GroupResponse struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	BranchIDs []string `json:"branch_ids"`
	Branches  []string `json:"branches"`
}

// ListGroups returns the tenant's groups with branch public ids and names.
func (s *Service) ListGroups(ctx context.Context, tenantID uint64) ([]GroupResponse, error) {
	rows, err := s.groups.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return s.groupResponses(ctx, tenantID, rows)
}

// CreateGroup validates and creates a group.
func (s *Service) CreateGroup(ctx context.Context, tenantID uint64, in GroupInput) (GroupResponse, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return GroupResponse{}, httpx.ErrValidation.WithDetails(map[string]any{"name": "required"})
	}
	g := Group{TenantID: tenantID, Name: name}
	if err := s.groups.Create(ctx, &g); err != nil {
		return GroupResponse{}, err
	}
	ids, err := s.branchIDsFromPublic(ctx, tenantID, in.BranchIDs)
	if err != nil {
		return GroupResponse{}, err
	}
	if err := s.groups.SetBranches(ctx, tenantID, g.ID, ids); err != nil {
		return GroupResponse{}, err
	}
	g.BranchIDs = ids
	out, err := s.groupResponses(ctx, tenantID, []Group{g})
	if err != nil {
		return GroupResponse{}, err
	}
	return out[0], nil
}

// UpdateGroup renames a group and/or replaces its branches.
func (s *Service) UpdateGroup(ctx context.Context, tenantID uint64, publicID string, in GroupInput) (GroupResponse, error) {
	g, err := s.groups.ByPublicID(ctx, tenantID, publicID)
	if err != nil {
		return GroupResponse{}, ErrGroupNotFound
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = g.Name
	}
	if err := s.groups.Update(ctx, tenantID, g.ID, name); err != nil {
		return GroupResponse{}, err
	}
	if in.BranchIDs != nil {
		ids, err := s.branchIDsFromPublic(ctx, tenantID, in.BranchIDs)
		if err != nil {
			return GroupResponse{}, err
		}
		if err := s.groups.SetBranches(ctx, tenantID, g.ID, ids); err != nil {
			return GroupResponse{}, err
		}
	}
	out, err := s.groups.ByPublicID(ctx, tenantID, publicID)
	if err != nil {
		return GroupResponse{}, err
	}
	rows, err := s.groupResponses(ctx, tenantID, []Group{out})
	if err != nil {
		return GroupResponse{}, err
	}
	return rows[0], nil
}

// DeleteGroup removes a group.
func (s *Service) DeleteGroup(ctx context.Context, tenantID uint64, publicID string) error {
	id, err := s.groups.GroupIDByPublicID(ctx, tenantID, publicID)
	if err != nil {
		return ErrGroupNotFound
	}
	return s.groups.Delete(ctx, tenantID, id)
}

// branchIDsFromPublic resolves and validates branch public ids in one shot.
func (s *Service) branchIDsFromPublic(ctx context.Context, tenantID uint64, pids []string) ([]uint64, error) {
	ids := make([]uint64, 0, len(pids))
	for _, pid := range pids {
		id, err := s.BranchByPublicID(ctx, tenantID, pid)
		if err != nil {
			return nil, httpx.ErrValidation.WithDetails(map[string]any{"branch_ids": "unknown branch " + pid})
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (s *Service) groupResponses(ctx context.Context, tenantID uint64, rows []Group) ([]GroupResponse, error) {
	names, pids, err := s.branchMaps(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]GroupResponse, len(rows))
	for i, g := range rows {
		out[i] = GroupResponse{ID: g.PublicID, Name: g.Name}
		for _, id := range g.BranchIDs {
			out[i].BranchIDs = append(out[i].BranchIDs, pids[id])
			out[i].Branches = append(out[i].Branches, names[id])
		}
	}
	return out, nil
}

// branchMaps returns id→public_id and id→name for the tenant's branches.
func (s *Service) branchMaps(ctx context.Context, tenantID uint64) (map[uint64]string, map[uint64]string, error) {
	list, err := s.repo.List(ctx, tenantID)
	if err != nil {
		return nil, nil, err
	}
	names := map[uint64]string{}
	pids := map[uint64]string{}
	for _, b := range list {
		names[b.ID] = b.Name
		pids[b.ID] = b.PublicID
	}
	return names, pids, nil
}

// GroupIDByPublicID resolves a group public id within the tenant (member scoping).
func (s *Service) GroupIDByPublicID(ctx context.Context, tenantID uint64, publicID string) (uint64, error) {
	return s.groups.GroupIDByPublicID(ctx, tenantID, publicID)
}
