package repository

import (
	"confera/cmd/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrCategoryNotFound = errors.New("category not found")
	ErrCategoryConflict = errors.New("category name already exists")
	ErrCategoryInUse    = errors.New("category is still being used by events")
)

type CategoryRepository struct {
	DB *sql.DB
}

func (r *CategoryRepository) GetAll(ctx context.Context) ([]models.CategoryResponse, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, name, description, created_at
		FROM public.categories
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	defer rows.Close()

	categories := make([]models.CategoryResponse, 0)

	for rows.Next() {
		var category models.CategoryResponse

		if err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Description,
			&category.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate categories: %w", err)
	}

	return categories, nil
}

func (r *CategoryRepository) GetByID(
	ctx context.Context,
	id int64,
) (*models.CategoryResponse, error) {
	var category models.CategoryResponse

	err := r.DB.QueryRowContext(ctx, `
		SELECT id, name, description, created_at
		FROM public.categories
		WHERE id = $1
	`, id).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCategoryNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	return &category, nil
}

func (r *CategoryRepository) Create(
	ctx context.Context,
	req models.CreateCategoryRequest,
) (*models.CategoryResponse, error) {
	var category models.CategoryResponse

	err := r.DB.QueryRowContext(ctx, `
		INSERT INTO public.categories (name, description)
		VALUES ($1, $2)
		RETURNING id, name, description, created_at
	`, req.Name, req.Description).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.CreatedAt,
	)

	if err != nil {
		if isCategoryUniqueViolation(err) {
			return nil, ErrCategoryConflict
		}

		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return &category, nil
}

func (r *CategoryRepository) Update(
	ctx context.Context,
	id int64,
	req models.UpdateCategoryRequest,
) (*models.CategoryResponse, error) {
	var category models.CategoryResponse

	err := r.DB.QueryRowContext(ctx, `
		UPDATE public.categories
		SET
			name = COALESCE($2, name),
			description = COALESCE($3, description)
		WHERE id = $1
		RETURNING id, name, description, created_at
	`, id, req.Name, req.Description).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCategoryNotFound
	}

	if err != nil {
		if isCategoryUniqueViolation(err) {
			return nil, ErrCategoryConflict
		}

		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	return &category, nil
}

func (r *CategoryRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.DB.ExecContext(ctx, `
		DELETE FROM public.categories
		WHERE id = $1
	`, id)

	if err != nil {
		if isCategoryForeignKeyViolation(err) {
			return ErrCategoryInUse
		}

		return fmt.Errorf("failed to delete category: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return ErrCategoryNotFound
	}

	return nil
}

func isCategoryUniqueViolation(err error) bool {
	if err == nil {
		return false
	}

	type sqlStater interface {
		SQLState() string
	}

	var stateErr sqlStater
	if errors.As(err, &stateErr) {
		return stateErr.SQLState() == "23505"
	}

	return strings.Contains(err.Error(), "23505") ||
		strings.Contains(err.Error(), "duplicate key")
}

func isCategoryForeignKeyViolation(err error) bool {
	if err == nil {
		return false
	}

	type sqlStater interface {
		SQLState() string
	}

	var stateErr sqlStater
	if errors.As(err, &stateErr) {
		return stateErr.SQLState() == "23503"
	}

	return strings.Contains(err.Error(), "23503") ||
		strings.Contains(err.Error(), "foreign key constraint")
}
