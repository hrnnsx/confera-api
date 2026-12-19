package service

import (
	"confera/cmd/models"
	"confera/cmd/repository"
	"context"
	"fmt"
	"path"
	"strings"
)

type UserService struct {
	UserRepo *repository.UserRepository
}

func (s *UserService) GetProfile(ctx context.Context, userID string) (models.ProfileResponse, error) {
	data, err := s.UserRepo.GetProfile(ctx, userID)
	if err != nil {
		return models.ProfileResponse{}, err
	}

	return data, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, req models.UpdateProfileRequest, userID string) error {
	if req.Phone == nil && req.ProfilePhoto == nil {
		return fmt.Errorf("at least one profile field must be provided")
	}

	if req.Phone != nil {
		phone := strings.TrimSpace(*req.Phone)
		if phone == "" {
			return fmt.Errorf("phone cannot be empty")
		}

		req.Phone = &phone
	}

	if req.ProfilePhoto != nil {
		photoPath := strings.TrimSpace(*req.ProfilePhoto)

		cleanPath := path.Clean(photoPath)

		if cleanPath != userID && !strings.HasPrefix(cleanPath, userID+"/") {
			return fmt.Errorf("invalid profile photo path")
		}

		if cleanPath != photoPath {
			return fmt.Errorf("invalid profile photo path")
		}

		if !strings.HasPrefix(photoPath, userID+"/") {
			return fmt.Errorf("invalid photo profile path.")
		}

		req.ProfilePhoto = &photoPath
	}

	return s.UserRepo.UpdateProfile(ctx, req, userID)
}
