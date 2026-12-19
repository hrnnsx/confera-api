package models

import "time"

type AdminGetUsersResponse struct {
	ID             string    `json:"id"`
	Role           string    `json:"role"`
	FullName       string    `json:"full_name"`
	IdentityNumber *string   `json:"identity_number"`
	Phone          *string   `json:"phone"`
	Institution    *string   `json:"institution"`
	ProfilePhoto   *string   `json:"profile_photo"`
	CreatedAt      time.Time `json:"created_at"`
}

type AdminUpdateRoleRequest struct {
	ID   string `json:"user_id" binding:"required"`
	Role string `json:"role" binding:"required"`
}
