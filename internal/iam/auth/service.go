package auth

import (
	"context"

	"github.com/alexedwards/argon2id"
	"github.com/wunlight/amigo/internal/iam/user"
)

type Service struct {
	userRepo user.Repository
}

func NewService(userRepo user.Repository) *Service {
	return &Service{userRepo: userRepo}
}

func (s *Service) Login(ctx context.Context, input LoginRequest) (UserResponse, error) {
	user, err := s.userRepo.GetByUsername(ctx, input.Username)
	if err != nil {
		return UserResponse{}, ErrInvalidCredentials
	}

	match, err := argon2id.ComparePasswordAndHash(input.Password, user.PasswordHash)
	if err != nil {
		return UserResponse{}, ErrInvalidCredentials
	}

	if !match {
		return UserResponse{}, ErrInvalidCredentials
	}

	return UserResponse{
		ID:       user.ID,
		Username: user.Username,
	}, nil
}
