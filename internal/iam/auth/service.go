package auth

import (
	"context"

	"github.com/alexedwards/argon2id"
	"github.com/wunlight/amigo/internal/iam/user"
)

type User struct {
	ID           string
	Username     string
	PasswordHash string
}

type AuthService struct {
	userRepo user.Repository
}

func NewAuthService(userRepo user.Repository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Login(ctx context.Context, input LoginRequest) (LoginResponse, error) {
	user, err := s.userRepo.GetByUsername(ctx, input.Username)
	if err != nil {
		return LoginResponse{}, ErrInvalidCredentials
	}

	match, err := argon2id.ComparePasswordAndHash(input.Password, user.PasswordHash)
	if err != nil {
		return LoginResponse{}, ErrInvalidCredentials
	}

	if !match {
		return LoginResponse{}, ErrInvalidCredentials
	}

	return LoginResponse{
		ID:       user.ID,
		Username: user.Username,
	}, nil
}
