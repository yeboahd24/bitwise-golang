package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID         int   `json:"user_id"`
	RoleID         int   `json:"role_id"`
	PermissionMask int64 `json:"permission_mask"`
	FeatureMask    int64 `json:"feature_mask"`
	jwt.RegisteredClaims
}

func GenerateToken(userID, roleID int, permissionMask, featureMask int64, secret string) (string, error) {
	claims := Claims{
		UserID:         userID,
		RoleID:         roleID,
		PermissionMask: permissionMask,
		FeatureMask:    featureMask,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrInvalidKey
}