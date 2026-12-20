package models

import (
	"errors"
	"time"
)

var (
	ErrEventNotOpen                 = errors.New("event is not open for registration")
	ErrEventCapacityReached         = errors.New("event capacity has been reached")
	ErrAlreadyRegistered            = errors.New("you are already registered for this event")
	ErrRegistrationNotFound         = errors.New("registration not found")
	ErrRegistrationStatusNotPending = errors.New("registration is not pending")
	ErrInvalidRegistrationStatus    = errors.New("invalid registration status")
	ErrTicketNotFound               = errors.New("ticket not found")
	ErrTicketAlreadyCheckedIn       = errors.New("ticket has already been checked in")
)

type TicketResponse struct {
	ID         int64     `json:"id"`
	TicketCode string    `json:"ticket_code"`
	QRToken    string    `json:"qr_token"`
	IssuedAt   time.Time `json:"issued_at"`
}

type RegistrationResponse struct {
	ID               int64           `json:"id"`
	EventID          int64           `json:"event_id"`
	EventTitle       string          `json:"event_title"`
	EventStartsAt    time.Time       `json:"event_starts_at"`
	EventEndsAt      time.Time       `json:"event_ends_at"`
	EventLocation    *string         `json:"event_location"`
	RegistrationCode string          `json:"registration_code"`
	Status           string          `json:"status"`
	RegisteredAt     time.Time       `json:"registered_at"`
	Ticket           *TicketResponse `json:"ticket,omitempty"`
}

type CreateRegistrationResponse struct {
	Message      string               `json:"message"`
	Registration RegistrationResponse `json:"registration"`
}

type UpdateRegistrationStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=accepted rejected"`
}

type EventRegistrationResponse struct {
	ID               int64      `json:"id"`
	UserID           string     `json:"user_id"`
	ParticipantName  string     `json:"participant_name"`
	IdentityNumber   *string    `json:"identity_number"`
	Institution      *string    `json:"institution"`
	RegistrationCode string     `json:"registration_code"`
	TicketCode       *string    `json:"ticket_code,omitempty"`
	Status           string     `json:"status"`
	RegisteredAt     time.Time  `json:"registered_at"`
	AttendanceStatus string     `json:"attendance_status"`
	CheckedInAt      *time.Time `json:"checked_in_at"`
}

type CheckInRequest struct {
	QRToken string `json:"qr_token" binding:"required"`
}

type CheckInResponse struct {
	Message          string    `json:"message"`
	RegistrationID   int64     `json:"registration_id"`
	ParticipantName  string    `json:"participant_name"`
	EventTitle       string    `json:"event_title"`
	AttendanceStatus string    `json:"attendance_status"`
	CheckedInAt      time.Time `json:"checked_in_at"`
}
