package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"confera/cmd/models"
)

type RegistrationRepository struct {
	DB *sql.DB
}

func randomToken(bytesLength int) (string, error) {
	value := make([]byte, bytesLength)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("generate secure token: %w", err)
	}

	return strings.TrimRight(
		base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(value),
		"=",
	), nil
}

func createTicket(ctx context.Context, tx *sql.Tx, registrationID int64) (models.TicketResponse, error) {
	var ticket models.TicketResponse

	ticketCode, err := randomToken(6)
	if err != nil {
		return ticket, err
	}

	qrBytes := make([]byte, 32)
	if _, err := rand.Read(qrBytes); err != nil {
		return ticket, fmt.Errorf("generate QR token: %w", err)
	}

	qrToken := base64.RawURLEncoding.EncodeToString(qrBytes)
	ticketCode = "TKT-" + ticketCode

	err = tx.QueryRowContext(ctx, `
		INSERT INTO tickets (
			registration_id,
			ticket_code,
			qr_token
		)
		VALUES ($1, $2, $3)
		RETURNING id, ticket_code, qr_token, issued_at
	`, registrationID, ticketCode, qrToken).Scan(
		&ticket.ID,
		&ticket.TicketCode,
		&ticket.QRToken,
		&ticket.IssuedAt,
	)
	if err != nil {
		return ticket, fmt.Errorf("create ticket: %w", err)
	}

	return ticket, nil
}

func (r *RegistrationRepository) CreateRegistration(ctx context.Context, eventID int64, userID string) (models.RegistrationResponse, error) {
	var response models.RegistrationResponse

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return response, fmt.Errorf("begin registration transaction: %w", err)
	}
	defer tx.Rollback()

	var eventStatus string
	var startsAt time.Time
	var capacity *int
	var eventTitle string
	var endsAt time.Time
	var location *string

	err = tx.QueryRowContext(ctx, `
		SELECT status, starts_at, capacity, title, ends_at, location
		FROM events
		WHERE id = $1
		FOR UPDATE
	`, eventID).Scan(
		&eventStatus,
		&startsAt,
		&capacity,
		&eventTitle,
		&endsAt,
		&location,
	)
	if err != nil {
		return response, fmt.Errorf("get event for registration: %w", err)
	}

	if eventStatus != "published" || !startsAt.After(time.Now()) {
		return response, models.ErrEventNotOpen
	}

	var existing bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM registrations
			WHERE user_id = $1 AND event_id = $2
		)
	`, userID, eventID).Scan(&existing)
	if err != nil {
		return response, fmt.Errorf("check existing registration: %w", err)
	}

	if existing {
		return response, models.ErrAlreadyRegistered
	}

	if capacity != nil {
		var registered int

		err = tx.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM registrations
			WHERE event_id = $1
			  AND status IN ('pending', 'accepted')
		`, eventID).Scan(&registered)
		if err != nil {
			return response, fmt.Errorf("count event registrations: %w", err)
		}

		if registered >= *capacity {
			return response, models.ErrEventCapacityReached
		}
	}

	registrationCode, err := randomToken(8)
	if err != nil {
		return response, err
	}
	registrationCode = "REG-" + registrationCode

	err = tx.QueryRowContext(ctx, `
		INSERT INTO registrations (
			user_id,
			event_id,
			registration_code,
			status
		)
		VALUES ($1, $2, $3, 'pending')
		RETURNING id, registered_at
	`, userID, eventID, registrationCode).Scan(
		&response.ID,
		&response.RegisteredAt,
	)
	if err != nil {
		return response, fmt.Errorf("create registration: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return response, fmt.Errorf("commit registration transaction: %w", err)
	}

	response.EventID = eventID
	response.EventTitle = eventTitle
	response.EventStartsAt = startsAt
	response.EventEndsAt = endsAt
	response.EventLocation = location
	response.RegistrationCode = registrationCode
	response.Status = "pending"

	return response, nil
}

func (r *RegistrationRepository) UpdateRegistrationStatus(
	ctx context.Context,
	eventID int64,
	registrationID int64,
	userID string,
	status string,
) (models.RegistrationResponse, error) {
	var response models.RegistrationResponse

	if status != "accepted" && status != "rejected" {
		return response, models.ErrInvalidRegistrationStatus
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return response, fmt.Errorf("begin registration status transaction: %w", err)
	}
	defer tx.Rollback()

	var ownerID string
	var eventTitle string
	var startsAt time.Time
	var endsAt time.Time
	var location *string

	err = tx.QueryRowContext(ctx, `
		SELECT created_by, title, starts_at, ends_at, location
		FROM events
		WHERE id = $1
		FOR UPDATE
	`, eventID).Scan(
		&ownerID,
		&eventTitle,
		&startsAt,
		&endsAt,
		&location,
	)
	if err != nil {
		return response, fmt.Errorf("get event for registration approval: %w", err)
	}

	if ownerID != userID {
		return response, models.ErrEventNotOwned
	}

	var registrationCode string
	var registeredAt time.Time
	var currentStatus string
	var registrationUserID string

	err = tx.QueryRowContext(ctx, `
		SELECT user_id, registration_code, status, registered_at
		FROM registrations
		WHERE id = $1 AND event_id = $2
		FOR UPDATE
	`, registrationID, eventID).Scan(
		&registrationUserID,
		&registrationCode,
		&currentStatus,
		&registeredAt,
	)
	if err != nil {
		return response, fmt.Errorf("get registration for status update: %w", err)
	}

	if currentStatus != "pending" {
		return response, models.ErrRegistrationStatusNotPending
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE registrations
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`, status, registrationID)
	if err != nil {
		return response, fmt.Errorf("update registration status: %w", err)
	}

	if status == "accepted" {
		ticket, err := createTicket(ctx, tx, registrationID)
		if err != nil {
			return response, err
		}
		response.Ticket = &ticket
	}

	if err := tx.Commit(); err != nil {
		return response, fmt.Errorf("commit registration status transaction: %w", err)
	}

	response.ID = registrationID
	response.EventID = eventID
	response.EventTitle = eventTitle
	response.EventStartsAt = startsAt
	response.EventEndsAt = endsAt
	response.EventLocation = location
	response.RegistrationCode = registrationCode
	response.Status = status
	response.RegisteredAt = registeredAt

	return response, nil
}

func (r *RegistrationRepository) GetMyRegistrations(ctx context.Context, userID string) ([]models.RegistrationResponse, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			r.id,
			r.event_id,
			e.title,
			e.starts_at,
			e.ends_at,
			e.location,
			r.registration_code,
			r.status,
			r.registered_at,
			t.id,
			t.ticket_code,
			t.qr_token,
			t.issued_at
		FROM registrations r
		JOIN events e ON e.id = r.event_id
		LEFT JOIN tickets t ON t.registration_id = r.id
		WHERE r.user_id = $1
		ORDER BY r.registered_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query user registrations: %w", err)
	}
	defer rows.Close()

	registrations := make([]models.RegistrationResponse, 0)

	for rows.Next() {
		var item models.RegistrationResponse
		var ticketID sql.NullInt64
		var ticketCode, qrToken sql.NullString
		var issuedAt sql.NullTime

		if err := rows.Scan(
			&item.ID,
			&item.EventID,
			&item.EventTitle,
			&item.EventStartsAt,
			&item.EventEndsAt,
			&item.EventLocation,
			&item.RegistrationCode,
			&item.Status,
			&item.RegisteredAt,
			&ticketID,
			&ticketCode,
			&qrToken,
			&issuedAt,
		); err != nil {
			return nil, fmt.Errorf("scan user registration: %w", err)
		}

		if ticketID.Valid {
			item.Ticket = &models.TicketResponse{
				ID:         ticketID.Int64,
				TicketCode: ticketCode.String,
				QRToken:    qrToken.String,
				IssuedAt:   issuedAt.Time,
			}
		}

		registrations = append(registrations, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user registrations: %w", err)
	}

	return registrations, nil
}

func (r *RegistrationRepository) GetRegistrationByID(ctx context.Context, registrationID int64, userID string) (models.RegistrationResponse, error) {
	var item models.RegistrationResponse
	var ticketID sql.NullInt64
	var ticketCode, qrToken sql.NullString
	var issuedAt sql.NullTime

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			r.id,
			r.event_id,
			e.title,
			e.starts_at,
			e.ends_at,
			e.location,
			r.registration_code,
			r.status,
			r.registered_at,
			t.id,
			t.ticket_code,
			t.qr_token,
			t.issued_at
		FROM registrations r
		JOIN events e ON e.id = r.event_id
		LEFT JOIN tickets t ON t.registration_id = r.id
		WHERE r.id = $1 AND r.user_id = $2
	`, registrationID, userID).Scan(
		&item.ID,
		&item.EventID,
		&item.EventTitle,
		&item.EventStartsAt,
		&item.EventEndsAt,
		&item.EventLocation,
		&item.RegistrationCode,
		&item.Status,
		&item.RegisteredAt,
		&ticketID,
		&ticketCode,
		&qrToken,
		&issuedAt,
	)
	if err != nil {
		return item, err
	}

	if ticketID.Valid {
		item.Ticket = &models.TicketResponse{
			ID:         ticketID.Int64,
			TicketCode: ticketCode.String,
			QRToken:    qrToken.String,
			IssuedAt:   issuedAt.Time,
		}
	}

	return item, nil
}

func (r *RegistrationRepository) GetEventRegistrations(ctx context.Context, eventID int64, userID string) ([]models.EventRegistrationResponse, error) {
	var ownerID string

	err := r.DB.QueryRowContext(ctx, `
		SELECT created_by
		FROM events
		WHERE id = $1
	`, eventID).Scan(&ownerID)
	if err != nil {
		return nil, err
	}

	if ownerID != userID {
		return nil, models.ErrEventNotOwned
	}

	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			r.id,
			r.user_id,
			p.full_name,
			p.identity_number,
			p.institution,
			r.registration_code,
			t.ticket_code,
			r.status,
			r.registered_at,
			COALESCE(a.status, 'absent'),
			a.checked_in_at
		FROM registrations r
		JOIN profiles p ON p.id = r.user_id
		LEFT JOIN tickets t ON t.registration_id = r.id
		LEFT JOIN attendances a ON a.registration_id = r.id
		WHERE r.event_id = $1
		ORDER BY r.registered_at ASC
	`, eventID)
	if err != nil {
		return nil, fmt.Errorf("query event registrations: %w", err)
	}
	defer rows.Close()

	registrations := make([]models.EventRegistrationResponse, 0)

	for rows.Next() {
		var item models.EventRegistrationResponse

		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.ParticipantName,
			&item.IdentityNumber,
			&item.Institution,
			&item.RegistrationCode,
			&item.TicketCode,
			&item.Status,
			&item.RegisteredAt,
			&item.AttendanceStatus,
			&item.CheckedInAt,
		); err != nil {
			return nil, fmt.Errorf("scan event registration: %w", err)
		}

		registrations = append(registrations, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate event registrations: %w", err)
	}

	return registrations, nil
}

func (r *RegistrationRepository) CheckIn(ctx context.Context, qrToken string, userID string) (models.CheckInResponse, error) {
	var response models.CheckInResponse

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return response, fmt.Errorf("begin check-in transaction: %w", err)
	}
	defer tx.Rollback()

	var registrationID int64
	var participantName, eventTitle, registrationStatus string

	err = tx.QueryRowContext(ctx, `
		SELECT
			r.id,
			p.full_name,
			e.title,
			r.status
		FROM tickets t
		JOIN registrations r ON r.id = t.registration_id
		JOIN profiles p ON p.id = r.user_id
		JOIN events e ON e.id = r.event_id
		WHERE t.qr_token = $1
		  AND e.created_by = $2
		FOR UPDATE OF r
	`, qrToken, userID).Scan(
		&registrationID,
		&participantName,
		&eventTitle,
		&registrationStatus,
	)

	if err != nil {
		return response, fmt.Errorf("find ticket: %w", err)
	}

	if registrationStatus != "accepted" {
		return response, models.ErrTicketNotFound
	}

	var existingStatus string

	err = tx.QueryRowContext(ctx, `
		SELECT status
		FROM attendances
		WHERE registration_id = $1
		FOR UPDATE
	`, registrationID).Scan(&existingStatus)

	var checkedInAt time.Time

	switch {
	case err == sql.ErrNoRows:
		err = tx.QueryRowContext(ctx, `
			INSERT INTO attendances (
				registration_id,
				checked_in_at,
				status
			)
			VALUES ($1, NOW(), 'present')
			RETURNING checked_in_at
		`, registrationID).Scan(&checkedInAt)

	case err != nil:
		return response, fmt.Errorf("get existing attendance: %w", err)

	case existingStatus == "present":
		return response, models.ErrTicketAlreadyCheckedIn

	default:
		err = tx.QueryRowContext(ctx, `
			UPDATE attendances
			SET
				status = 'present',
				checked_in_at = NOW()
			WHERE registration_id = $1
			RETURNING checked_in_at
		`, registrationID).Scan(&checkedInAt)
	}

	if err != nil {
		return response, fmt.Errorf("update check-in attendance: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return response, fmt.Errorf("commit check-in transaction: %w", err)
	}

	return models.CheckInResponse{
		Message:          "participant checked in successfully",
		RegistrationID:   registrationID,
		ParticipantName:  participantName,
		EventTitle:       eventTitle,
		AttendanceStatus: "present",
		CheckedInAt:      checkedInAt,
	}, nil
}
