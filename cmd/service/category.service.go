package service

import (
	"confera/cmd/models"
	"confera/cmd/repository"
	"context"
	"errors"
	"strings"
)

var ErrInvalidCategory = errors.New("invalid category request")

type CategoryService struct {
	CategoryRepo *repository.CategoryRepository
}

func (s *CategoryService) GetAll(
	ctx context.Context,
) ([]models.CategoryResponse, error) {
	return s.CategoryRepo.GetAll(ctx)
}

func (s *CategoryService) GetByID(
	ctx context.Context,
	id int64,
) (*models.CategoryResponse, error) {
	return s.CategoryRepo.GetByID(ctx, id)
}

func (s *CategoryService) Create(
	ctx context.Context,
	req models.CreateCategoryRequest,
) (*models.CategoryResponse, error) {
	req.Name = strings.TrimSpace(req.Name)

	if req.Name == "" {
		return nil, ErrInvalidCategory
	}

	if req.Description != nil {
		description := strings.TrimSpace(*req.Description)
		req.Description = &description
	}

	return s.CategoryRepo.Create(ctx, req)
}

func (s *CategoryService) Update(
	ctx context.Context,
	id int64,
	req models.UpdateCategoryRequest,
) (*models.CategoryResponse, error) {
	if req.Name == nil && req.Description == nil {
		return nil, ErrInvalidCategory
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)

		if name == "" {
			return nil, ErrInvalidCategory
		}

		req.Name = &name
	}

	if req.Description != nil {
		description := strings.TrimSpace(*req.Description)
		req.Description = &description
	}

	return s.CategoryRepo.Update(ctx, id, req)
}

func (s *CategoryService) Delete(ctx context.Context, id int64) error {
	return s.CategoryRepo.Delete(ctx, id)
}
