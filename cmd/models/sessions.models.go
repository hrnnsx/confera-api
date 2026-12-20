package models

import "time"

type SessionSpeakerRequest struct {
	SpeakerID         int64  `json:"speaker_id" binding:"required,gt=0"`
	ParticipationRole string `json:"participation_role" binding:"required,oneof=speaker moderator keynote_speaker panelist"`
}

type SessionSpeakerResponse struct {
	ID                int64  `json:"id"`
	FullName          string `json:"full_name"`
	Email             string `json:"email,omitempty"`
	Photo             string `json:"photo,omitempty"`
	Institution       string `json:"institution,omitempty"`
	Position          string `json:"position,omitempty"`
	Biography         string `json:"biography,omitempty"`
	ParticipationRole string `json:"participation_role"`
}

type CreateSessionRequest struct {
	Title       string                  `json:"title" binding:"required"`
	Description *string                 `json:"description"`
	StartsAt    time.Time               `json:"starts_at" binding:"required"`
	EndsAt      time.Time               `json:"ends_at" binding:"required"`
	Location    *string                 `json:"location"`
	Speakers    []SessionSpeakerRequest `json:"speakers"`
}

type UpdateSessionRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	Location    *string    `json:"location"`
}

type SessionResponse struct {
	ID          int64                    `json:"id"`
	EventID     int64                    `json:"event_id"`
	Title       string                   `json:"title"`
	Description *string                  `json:"description,omitempty"`
	StartsAt    time.Time                `json:"starts_at"`
	EndsAt      time.Time                `json:"ends_at"`
	Location    *string                  `json:"location,omitempty"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
	Speakers    []SessionSpeakerResponse `json:"speakers"`
}
