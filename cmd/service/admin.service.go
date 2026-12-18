package service

import (
	"confera/cmd/models"
	"confera/cmd/repository"
	"context"
)

type AdminService struct {
	AdminRepo *repository.AdminRepository
}

func (s *AdminService) GetUsers(ctx context.Context) ([]models.AdminGetUsersResponse, error) {
	return s.AdminRepo.GetUsers(ctx)
}
