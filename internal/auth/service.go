package auth

import (
	"context"
	"database/sql"
	"errors"

	"bitwise/internal/db"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	queries   *db.Queries
	jwtSecret string
}

func NewService(queries *db.Queries, jwtSecret string) *Service {
	return &Service{
		queries:   queries,
		jwtSecret: jwtSecret,
	}
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	RoleID   int32  `json:"role_id"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string  `json:"token"`
	User  db.User `json:"user"`
}

func (s *Service) Register(req RegisterRequest) (*AuthResponse, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user, err := s.queries.CreateUser(context.Background(), db.CreateUserParams{
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		RoleID:       sql.NullInt32{Int32: req.RoleID, Valid: true},
		FeatureMask:  0,
	})
	if err != nil {
		return nil, err
	}

	role, err := s.queries.GetRole(context.Background(), req.RoleID)
	if err != nil {
		return nil, err
	}

	token, err := GenerateToken(int(user.ID), int(user.RoleID.Int32), role.PermissionMask, user.FeatureMask, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: user}, nil
}

func (s *Service) Login(req LoginRequest) (*AuthResponse, error) {
	user, err := s.queries.GetUserByEmail(context.Background(), req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	role, err := s.queries.GetRole(context.Background(), user.RoleID.Int32)
	if err != nil {
		return nil, err
	}

	token, err := GenerateToken(int(user.ID), int(user.RoleID.Int32), role.PermissionMask, user.FeatureMask, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: user}, nil
}