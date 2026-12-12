package services

import (
	"confera/cmd/models"
	"confera/cmd/repository"
	"context"
	"errors"
	"strings"
)

type AuthService struct {
	AuthRepo *repository.SupabaseAuthRepository
}

func (s *AuthService) Register(ctx context.Context, req models.RegisterRequest) error {

	if req.Password != req.ConfirmedPassword {
		return errors.New("passwords do not match")
	}
	if strings.TrimSpace(req.FullName) == "" {
		return errors.New("full name is required")
	}
	if strings.TrimSpace(req.IdentityNumber) == "" {
		return errors.New("identity number is required")
	}
	if strings.TrimSpace(req.Institution) == "" {
		return errors.New("institution is required")
	}

	return s.AuthRepo.Register(ctx, req)
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (models.LoginResponse, error) {
	return s.AuthRepo.Login(ctx, req)
}
