package repository

import (
	"confera/cmd/models"
	"context"
	"database/sql"
	"fmt"
)

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) GetProfile(ctx context.Context, userID string) (models.ProfileResponse, error) {
	row := r.DB.QueryRowContext(
		ctx,
		`SELECT p.id, p.full_name, p.identity_number, p.phone, p.institution, p.profile_photo, r.name AS role FROM profiles p INNER JOIN roles r ON p.role_id = r.id WHERE p.id = $1;`,
		userID,
	)

	var data models.ProfileResponse
	err := row.Scan(
		&data.ID,
		&data.FullName,
		&data.IdentityNumber,
		&data.Phone,
		&data.Institution,
		&data.ProfilePhoto,
		&data.Role,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.ProfileResponse{}, fmt.Errorf("profile not found.")
		}
		return models.ProfileResponse{}, fmt.Errorf("failed to get user information: %w", err)
	}

	return data, nil
}

func (r *UserRepository) UpdateProfile(ctx context.Context, req models.UpdateProfileRequest, userID string) error {
	result, err := r.DB.ExecContext(
		ctx,
		"UPDATE profiles SET phone = COALESCE($1, phone), profile_photo = COALESCE($2, profile_photo) WHERE id = $3",
		req.Phone, req.ProfilePhoto, userID,
	)
	if err != nil {
		return fmt.Errorf("failed to update profile: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected row: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("profile not found.")
	}

	return nil
}
