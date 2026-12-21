package models

import (
	"errors"
	"time"
)

var (
	ErrEventNotOwned                   = errors.New("event does not belong to this user")
	ErrEventAlreadyCompleted           = errors.New("event is already completed")
	ErrEventCancelled                  = errors.New("cancelled event cannot be completed")
	ErrInvalidEventStatus              = errors.New("invalid event status")
	ErrInvalidStatusTransition         = errors.New("invalid event status transition")
	ErrEventStatusNotAllowed           = errors.New("not allowed to change event status")
	ErrEventCapacityBelowRegistrations = errors.New("event capacity cannot be lower than the number of active registrations")
)

type CreateEventRequest struct {
	CategoryID  int64                       `json:"category_id" binding:"required"`
	Title       string                      `json:"title" binding:"required"`
	Organizer   string                      `json:"organizer" binding:"required"`
	Theme       *string                     `json:"theme"`
	Description *string                     `json:"description"`
	StartsAt    time.Time                   `json:"starts_at" binding:"required"`
	EndsAt      time.Time                   `json:"ends_at" binding:"required"`
	Location    *string                     `json:"location"`
	Capacity    *int                        `json:"capacity"`
	Speakers    []CreateEventSpeakerRequest `json:"speakers"`
	Sessions    []CreateEventSessionRequest `json:"sessions"`
	Agendas     []CreateEventAgendaRequest  `json:"agendas"`
}

type CreateEventSpeakerRequest struct {
	FullName          string  `json:"full_name" binding:"required"`
	Email             *string `json:"email"`
	Photo             *string `json:"photo"`
	Institution       *string `json:"institution"`
	Position          *string `json:"position"`
	Biography         *string `json:"biography"`
	ParticipationRole string  `json:"participation_role"`
}

type CreateEventSessionRequest struct {
	Title          string    `json:"title" binding:"required"`
	Description    *string   `json:"description"`
	StartsAt       time.Time `json:"starts_at" binding:"required"`
	EndsAt         time.Time `json:"ends_at" binding:"required"`
	Location       *string   `json:"location"`
	SpeakerIndexes []int     `json:"speaker_indexes"`
}

type CreateEventAgendaRequest struct {
	SessionIndex *int      `json:"session_index"`
	Title        string    `json:"title" binding:"required"`
	Description  *string   `json:"description"`
	StartsAt     time.Time `json:"starts_at" binding:"required"`
	EndsAt       time.Time `json:"ends_at" binding:"required"`
}

type EventResponse struct {
	ID           int64                  `json:"id"`
	CategoryID   int64                  `json:"category_id"`
	CategoryName string                 `json:"category_name"`
	Title        string                 `json:"title"`
	Organizer    string                 `json:"organizer"`
	Theme        *string                `json:"theme"`
	Description  *string                `json:"description"`
	StartsAt     time.Time              `json:"starts_at"`
	EndsAt       time.Time              `json:"ends_at"`
	Location     *string                `json:"location"`
	Capacity     *int                   `json:"capacity"`
	Status       string                 `json:"status"`
	CreatedAt    time.Time              `json:"created_at"`
	Speakers     []EventSpeakerResponse `json:"speakers"`
	Sessions     []SessionResponse      `json:"sessions"`
	Agendas      []AgendaResponse       `json:"agendas"`
}

type EventSpeakerResponse struct {
	ID                int64   `json:"id"`
	FullName          string  `json:"full_name"`
	Email             *string `json:"email"`
	Photo             *string `json:"photo"`
	Institution       *string `json:"institution"`
	Position          *string `json:"position"`
	Biography         *string `json:"biography"`
	ParticipationRole string  `json:"participation_role"`
}

type UpdateEventRequest struct {
	CategoryID  *int64                       `json:"category_id"`
	Title       *string                      `json:"title"`
	Organizer   *string                      `json:"organizer"`
	Theme       *string                      `json:"theme"`
	Description *string                      `json:"description"`
	StartsAt    *time.Time                   `json:"starts_at"`
	EndsAt      *time.Time                   `json:"ends_at"`
	Location    *string                      `json:"location"`
	Capacity    *int                         `json:"capacity"`
	Speakers    *[]CreateEventSpeakerRequest `json:"speakers"`
	Sessions    *[]CreateEventSessionRequest `json:"sessions"`
	Agendas     *[]CreateEventAgendaRequest  `json:"agendas"`
}

type UpdateEventStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
