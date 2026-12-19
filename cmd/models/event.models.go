package models

import (
	"time"
)

type CreateEventRequest struct {
	CategoryID      int64     `json:"category_id" binding:"required"`
	Title           string    `json:"title" binding:"required"`
	Theme           *string   `json:"theme"`
	Description     *string   `json:"description"`
	StartsAt        time.Time `json:"starts_at" binding:"required"`
	EndsAt          time.Time `json:"ends_at" binding:"required"`
	Location        *string   `json:"location"`
	RegistrationFee float64   `json:"registration_fee"`
	Capacity        *int      `json:"capacity"`
}

type EventResponse struct {
	ID              int64     `json:"id"`
	CategoryID      int64     `json:"category_id"`
	CategoryName    string    `json:"category_name"`
	Title           string    `json:"title"`
	Theme           *string   `json:"theme"`
	Description     *string   `json:"description"`
	StartsAt        time.Time `json:"starts_at"`
	EndsAt          time.Time `json:"ends_at"`
	Location        *string   `json:"location"`
	RegistrationFee float64   `json:"registration_fee"`
	Capacity        *int      `json:"capacity"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}
