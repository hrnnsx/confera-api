package repository

import (
	"confera/cmd/models"
	"context"
	"database/sql"
	"fmt"
)

type AdminRepository struct {
	DB *sql.DB
}

func (r *AdminRepository) GetUsers(ctx context.Context) ([]models.AdminGetUsersResponse, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT p.id, r.name AS role, p.full_name, p.identity_number, p.phone, p.institution, p.profile_photo, p.created_at FROM profiles p JOIN roles r ON r.id = p.role_id ORDER BY p.created_at DESC;`)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("users not found")
		}
		return nil, fmt.Errorf("failed to get users: %w", err)
	}
	defer rows.Close()

	var users []models.AdminGetUsersResponse

	for rows.Next() {
		var user models.AdminGetUsersResponse

		err := rows.Scan(
			&user.ID,
			&user.Role,
			&user.FullName,
			&user.IdentityNumber,
			&user.Phone,
			&user.Institution,
			&user.ProfilePhoto,
			&user.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}

		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate users: %w", err)
	}

	return users, nil
}
