package users

import (
	"context"
	"database/sql"

	"bitwise/internal/db"
)

type Service struct {
	queries *db.Queries
}

func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

type CreateUserRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	RoleID      int32  `json:"role_id"`
	FeatureMask int64  `json:"feature_mask"`
}

type UpdateRoleRequest struct {
	RoleID int32 `json:"role_id"`
}

type UpdateFeaturesRequest struct {
	FeatureMask int64 `json:"feature_mask"`
}

func (s *Service) GetUser(userID int32) (db.User, error) {
	return s.queries.GetUser(context.Background(), userID)
}

func (s *Service) ListUsers() ([]db.ListUsersRow, error) {
	return s.queries.ListUsers(context.Background())
}

func (s *Service) UpdateUserRole(userID int32, req UpdateRoleRequest) (db.User, error) {
	return s.queries.UpdateUserRole(context.Background(), db.UpdateUserRoleParams{
		ID:     userID,
		RoleID: sql.NullInt32{Int32: req.RoleID, Valid: true},
	})
}

func (s *Service) UpdateUserFeatures(userID int32, req UpdateFeaturesRequest) (db.User, error) {
	return s.queries.UpdateUserFeatures(context.Background(), db.UpdateUserFeaturesParams{
		ID:          userID,
		FeatureMask: req.FeatureMask,
	})
}