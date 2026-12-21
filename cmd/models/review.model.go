package models

import (
	"errors"
	"time"
)

var (
	ErrReviewAlreadyExists = errors.New("review already exists")
	ErrReviewNotFound      = errors.New("review not found")
	ErrReviewNotAllowed    = errors.New("review is not allowed")
	ErrInvalidReview       = errors.New("invalid review data")
	ErrEventNotCompleted   = errors.New("event has not been completed")
)

type CreateReviewRequest struct {
	RegistrationID int64   `json:"registration_id" binding:"required,gt=0"`
	Rating         int16   `json:"rating" binding:"required,gte=1,lte=5"`
	Comment        *string `json:"comment"`
}

type UpdateReviewRequest struct {
	Rating  *int16  `json:"rating" binding:"omitempty,gte=1,lte=5"`
	Comment *string `json:"comment"`
}

type ReviewResponse struct {
	ID              int64     `json:"id"`
	RegistrationID  int64     `json:"registration_id"`
	EventID         int64     `json:"event_id"`
	EventTitle      string    `json:"event_title"`
	ParticipantName string    `json:"participant_name"`
	Rating          int16     `json:"rating"`
	Comment         *string   `json:"comment,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
