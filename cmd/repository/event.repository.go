package repository

import (
	"confera/cmd/models"
	"context"
	"database/sql"
	"fmt"
)

type EventRepository struct {
	DB *sql.DB
}

func (r *EventRepository) CreateEvent(ctx context.Context, req models.CreateEventRequest, userID string) (int64, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var eventID int64

	err = tx.QueryRowContext(
		ctx,
		`
		INSERT INTO public.events (
			category_id,
			title,
			theme,
			description,
			starts_at,
			ends_at,
			location,
			registration_fee,
			capacity,
			created_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
		`,
		req.CategoryID,
		req.Title,
		req.Theme,
		req.Description,
		req.StartsAt,
		req.EndsAt,
		req.Location,
		req.RegistrationFee,
		req.Capacity,
		userID,
	).Scan(&eventID)

	if err != nil {
		return 0, fmt.Errorf("failed to create event: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`
		INSERT INTO public.event_committees (
			event_id,
			user_id,
			position
		)
		VALUES ($1, $2, $3)
		`,
		eventID,
		userID,
		"organizer",
	)

	if err != nil {
		return 0, fmt.Errorf("failed to assign event organizer: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return eventID, nil
}

func (r *EventRepository) GetAllEvents(ctx context.Context) ([]models.EventResponse, error) {

	query := `
        SELECT
            e.id,
            e.category_id,
            c.name AS category_name,
            e.title,
            e.theme,
            e.description,
            e.starts_at,
            e.ends_at,
            e.location,
            e.registration_fee,
            e.capacity,
            e.status,
            e.created_at
        FROM public.events e
        JOIN public.categories c
            ON c.id = e.category_id
        ORDER BY e.created_at DESC
    `

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}
	defer rows.Close()

	events := make([]models.EventResponse, 0)

	for rows.Next() {
		var event models.EventResponse

		err := rows.Scan(
			&event.ID,
			&event.CategoryID,
			&event.CategoryName,
			&event.Title,
			&event.Theme,
			&event.Description,
			&event.StartsAt,
			&event.EndsAt,
			&event.Location,
			&event.RegistrationFee,
			&event.Capacity,
			&event.Status,
			&event.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate events: %w", err)
	}

	return events, nil
}
