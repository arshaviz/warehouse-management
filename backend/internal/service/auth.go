package service

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"warehouse/internal/apperr"
	"warehouse/internal/model"
	"warehouse/internal/repository"
)

type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

type AuthService struct {
	users  *repository.UserRepo
	secret []byte
	expiry time.Duration
}

func NewAuthService(users *repository.UserRepo, secret string, expiry time.Duration) *AuthService {
	return &AuthService{users: users, secret: []byte(secret), expiry: expiry}
}

// Login verifies credentials and returns a signed JWT plus the user.
func (a *AuthService) Login(ctx context.Context, in model.LoginInput) (string, model.User, error) {
	u, err := a.users.ByUsername(ctx, in.Username)
	if err != nil {
		return "", u, apperr.ErrUnauthorized
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		return "", u, apperr.ErrUnauthorized
	}
	now := time.Now()
	claims := Claims{
		Username: u.Username,
		Role:     u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(a.expiry)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.secret)
	return token, u, err
}

// Parse validates a token and returns its claims (used by auth middleware).
func (a *AuthService) Parse(token string) (*Claims, error) {
	c := &Claims{}
	_, err := jwt.ParseWithClaims(token, c, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, apperr.ErrUnauthorized
		}
		return a.secret, nil
	})
	if err != nil {
		return nil, apperr.ErrUnauthorized
	}
	return c, nil
}
