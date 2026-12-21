package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"confera/cmd/models"
)

type AttendanceRepository struct {
	DB *sql.DB
}

func (r *AttendanceRepository) GetMyAttendance(ctx context.Context, userID string) ([]models.AttendanceResponse, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			a.id,
			r.id,
			e.id,
			e.title,
			p.full_name,
			p.identity_number,
			p.institution,
			r.registration_code,
			COALESCE(a.status, 'absent'),
			a.checked_in_at,
			EXISTS (
				SELECT 1
				FROM certificates c
				WHERE c.registration_id = r.id
			)
		FROM registrations r
		JOIN events e ON e.id = r.event_id
		JOIN profiles p ON p.id = r.user_id
		LEFT JOIN attendances a ON a.registration_id = r.id
		WHERE r.user_id = $1
		  AND r.status = 'accepted'
		ORDER BY e.starts_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query participant attendance: %w", err)
	}
	defer rows.Close()

	result := make([]models.AttendanceResponse, 0)

	for rows.Next() {
		var item models.AttendanceResponse
		var attendanceID sql.NullInt64

		if err := rows.Scan(
			&attendanceID,
			&item.RegistrationID,
			&item.EventID,
			&item.EventTitle,
			&item.ParticipantName,
			&item.IdentityNumber,
			&item.Institution,
			&item.RegistrationCode,
			&item.Status,
			&item.CheckedInAt,
			&item.CertificateIssued,
		); err != nil {
			return nil, fmt.Errorf("scan participant attendance: %w", err)
		}

		if attendanceID.Valid {
			id := attendanceID.Int64
			item.AttendanceID = &id
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate participant attendance: %w", err)
	}

	return result, nil
}

func (r *AttendanceRepository) GetEventAttendance(ctx context.Context, eventID int64, userID string) ([]models.AttendanceResponse, error) {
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
			a.id,
			r.id,
			e.id,
			e.title,
			p.full_name,
			p.identity_number,
			p.institution,
			r.registration_code,
			COALESCE(a.status, 'absent'),
			a.checked_in_at,
			EXISTS (
				SELECT 1
				FROM certificates c
				WHERE c.registration_id = r.id
			)
		FROM registrations r
		JOIN events e ON e.id = r.event_id
		JOIN profiles p ON p.id = r.user_id
		LEFT JOIN attendances a ON a.registration_id = r.id
		WHERE r.event_id = $1
		  AND r.status = 'accepted'
		ORDER BY r.registered_at ASC
	`, eventID)

	if err != nil {
		return nil, fmt.Errorf("query event attendance: %w", err)
	}
	defer rows.Close()

	result := make([]models.AttendanceResponse, 0)

	for rows.Next() {
		var item models.AttendanceResponse
		var attendanceID sql.NullInt64

		if err := rows.Scan(
			&attendanceID,
			&item.RegistrationID,
			&item.EventID,
			&item.EventTitle,
			&item.ParticipantName,
			&item.IdentityNumber,
			&item.Institution,
			&item.RegistrationCode,
			&item.Status,
			&item.CheckedInAt,
			&item.CertificateIssued,
		); err != nil {
			return nil, fmt.Errorf("scan event attendance: %w", err)
		}

		if attendanceID.Valid {
			id := attendanceID.Int64
			item.AttendanceID = &id
		}

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate event attendance: %w", err)
	}

	return result, nil
}

func (r *AttendanceRepository) UpdateAttendance(ctx context.Context, registrationID int64, userID string, status string) (models.AttendanceResponse, error) {
	var response models.AttendanceResponse

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return response, fmt.Errorf("begin attendance transaction: %w", err)
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
		SELECT
			r.id,
			e.id,
			e.title,
			p.full_name,
			p.identity_number,
			p.institution,
			r.registration_code,
			EXISTS (
				SELECT 1
				FROM certificates c
				WHERE c.registration_id = r.id
			)
		FROM registrations r
		JOIN events e ON e.id = r.event_id
		JOIN profiles p ON p.id = r.user_id
		WHERE r.id = $1
		  AND e.created_by = $2
		  AND r.status = 'accepted'
		FOR UPDATE OF r
	`,
		registrationID,
		userID,
	).Scan(
		&response.RegistrationID,
		&response.EventID,
		&response.EventTitle,
		&response.ParticipantName,
		&response.IdentityNumber,
		&response.Institution,
		&response.RegistrationCode,
		&response.CertificateIssued,
	)

	if err != nil {
		return response, err
	}

	var checkedInAt *time.Time

	if status == "present" {
		now := time.Now()
		checkedInAt = &now
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO attendances (
			registration_id,
			status,
			checked_in_at
		)
		VALUES ($1, $2, $3)
		ON CONFLICT (registration_id)
		DO UPDATE SET
			status = EXCLUDED.status,
			checked_in_at = EXCLUDED.checked_in_at
		RETURNING id, checked_in_at
	`,
		registrationID,
		status,
		checkedInAt,
	).Scan(
		&response.AttendanceID,
		&response.CheckedInAt,
	)

	if err != nil {
		return response, fmt.Errorf("update attendance: %w", err)
	}

	response.Status = status

	if err := tx.Commit(); err != nil {
		return response, fmt.Errorf("commit attendance transaction: %w", err)
	}

	return response, nil
}
