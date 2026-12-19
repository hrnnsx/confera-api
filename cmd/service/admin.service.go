package service

import (
	"confera/cmd/models"
	"confera/cmd/repository"
	"context"
	"fmt"

	"github.com/google/uuid"
)

type AdminService struct {
	AdminRepo *repository.AdminRepository
}

func (s *AdminService) GetUsers(ctx context.Context) ([]models.AdminGetUsersResponse, error) {
	return s.AdminRepo.GetUsers(ctx)
}

func (s *AdminService) UpdateUserRole(ctx context.Context, req models.AdminUpdateRoleRequest) error {
	if _, err := uuid.Parse(req.ID); err != nil {
		return fmt.Errorf("invalid user ID")
	}

	switch req.Role {
	case "participant", "committee":
	default:
		return fmt.Errorf("invalid role: only participant and committee are allowed")
	}

	return s.AdminRepo.UpdateUserRole(ctx, req.ID, req.Role)
}
