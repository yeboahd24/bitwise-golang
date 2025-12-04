package roles

import (
	"context"

	"bitwise/internal/db"
)

type Service struct {
	queries *db.Queries
}

func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

type CreateRoleRequest struct {
	Name           string `json:"name"`
	PermissionMask int64  `json:"permission_mask"`
}

type UpdatePermissionsRequest struct {
	PermissionMask int64 `json:"permission_mask"`
}

func (s *Service) CreateRole(req CreateRoleRequest) (db.Role, error) {
	return s.queries.CreateRole(context.Background(), db.CreateRoleParams{
		Name:           req.Name,
		PermissionMask: req.PermissionMask,
	})
}

func (s *Service) ListRoles() ([]db.Role, error) {
	return s.queries.ListRoles(context.Background())
}

func (s *Service) UpdatePermissions(roleID int32, req UpdatePermissionsRequest) (db.Role, error) {
	return s.queries.UpdateRolePermissions(context.Background(), db.UpdateRolePermissionsParams{
		ID:             roleID,
		PermissionMask: req.PermissionMask,
	})
}