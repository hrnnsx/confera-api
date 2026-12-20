package models

import "time"

type CreateAgendaRequest struct {
	SessionID   *int64    `json:"session_id"`
	Title       string    `json:"title" binding:"required"`
	Description *string   `json:"description"`
	StartsAt    time.Time `json:"starts_at" binding:"required"`
	EndsAt      time.Time `json:"ends_at" binding:"required"`
}

type UpdateAgendaRequest struct {
	SessionID   *int64     `json:"session_id"`
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
}

type AgendaResponse struct {
	ID          int64     `json:"id"`
	EventID     int64     `json:"event_id"`
	SessionID   *int64    `json:"session_id,omitempty"`
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
