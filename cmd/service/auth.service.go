package service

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
	req.FullName = strings.TrimSpace(req.FullName)
	req.IdentityNumber = strings.TrimSpace(req.IdentityNumber)
	req.Institution = strings.TrimSpace(req.Institution)
	req.Email = strings.TrimSpace(req.Email)

	if req.Password != req.ConfirmedPassword {
		return errors.New("passwords do not match")
	}

	if req.FullName == "" {
		return errors.New("full name is required")
	}

	if req.IdentityNumber == "" {
		return errors.New("identity number is required")
	}

	if req.Institution == "" {
		return errors.New("institution is required")
	}

	return s.AuthRepo.Register(ctx, req)
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (models.LoginResponse, error) {
	req.Email = strings.TrimSpace(req.Email)

	if req.Email == "" || req.Password == "" {
		return models.LoginResponse{}, errors.New("email and password are required")
	}

	return s.AuthRepo.Login(ctx, req)
}
