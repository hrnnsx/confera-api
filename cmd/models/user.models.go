package models

import "time"

type Profile struct {
	ID             string
	RoleID         int16
	FullName       string
	IdentityNumber *string
	Phone          *string
	Institution    *string
	ProfilePhoto   *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ** Auth DTO
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

type SupabaseLoginPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email             string `json:"email" binding:"required,email"`
	FullName          string `json:"full_name" binding:"required"`
	IdentityNumber    string `json:"identity_number" binding:"required"`
	Institution       string `json:"institution" binding:"required"`
	Password          string `json:"password" binding:"required,min=8"`
	ConfirmedPassword string `json:"confirmed_password" binding:"required,eqfield=Password"`
}

type RegisterResponse struct {
	Message string `json:"message"`
}

type SupabaseRegisterPayload struct {
	Email    string         `json:"email"`
	Password string         `json:"password"`
	Data     map[string]any `json:"data"`
}

// ** Profile DTO
type ProfileResponse struct {
	ID             string  `json:"id"`
	Role           string  `json:"role"`
	FullName       string  `json:"full_name"`
	IdentityNumber *string `json:"identity_number"`
	Phone          *string `json:"phone"`
	Institution    *string `json:"institution"`
	ProfilePhoto   *string `json:"profile_photo"`
}

type UpdateProfileRequest struct {
	Phone        *string `json:"phone"`
	ProfilePhoto *string `json:"profile_photo"`
}

// ** Admin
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
