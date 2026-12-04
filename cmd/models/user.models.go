package models

import "time"

type Profile struct {
	ID             string
	RoleID         int32
	FullName       string
	IdentityNumber *string
	Phone          *string
	Institution    *string
	ProfilePhoto   *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
