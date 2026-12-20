package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"confera/cmd/models"
)

type EventRepository struct {
	DB *sql.DB
}

func (r *EventRepository) CreateEvent(ctx context.Context, req models.CreateEventRequest, userID string) (int64, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin event transaction: %w", err)
	}
	defer tx.Rollback()

	var eventID int64

	query := `
		INSERT INTO events (
			category_id,
			organizer,
			title,
			theme,
			description,
			starts_at,
			ends_at,
			location,
			capacity,
			created_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id;
	`

	err = tx.QueryRowContext(
		ctx,
		query,
		req.CategoryID,
		req.Organizer,
		req.Title,
		req.Theme,
		req.Description,
		req.StartsAt,
		req.EndsAt,
		req.Location,
		req.Capacity,
		userID,
	).Scan(&eventID)

	if err != nil {
		return 0, fmt.Errorf("create event: %w", err)
	}

	for _, speaker := range req.Speakers {
		var speakerID int64

		speakerQuery := `
			INSERT INTO speakers (
				full_name,
				email,
				photo,
				institution,
				position,
				biography
			)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id;
		`

		err = tx.QueryRowContext(
			ctx,
			speakerQuery,
			speaker.FullName,
			speaker.Email,
			speaker.Photo,
			speaker.Institution,
			speaker.Position,
			speaker.Biography,
		).Scan(&speakerID)

		if err != nil {
			return 0, fmt.Errorf("create speaker: %w", err)
		}

		participationRole := speaker.ParticipationRole
		if participationRole == "" {
			participationRole = "speaker"
		}

		eventSpeakerQuery := `
			INSERT INTO event_speakers (
				event_id,
				speaker_id,
				participation_role
			)
			VALUES ($1, $2, $3);
		`

		_, err = tx.ExecContext(
			ctx,
			eventSpeakerQuery,
			eventID,
			speakerID,
			participationRole,
		)

		if err != nil {
			return 0, fmt.Errorf("assign speaker to event: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit event transaction: %w", err)
	}

	return eventID, nil
}

func (r *EventRepository) getAllEventSpeakers(ctx context.Context) (map[int64][]models.EventSpeakerResponse, error) {
	query := `
		SELECT
			es.event_id,
			s.id,
			s.full_name,
			s.email,
			s.photo,
			s.institution,
			s.position,
			s.biography,
			es.participation_role
		FROM event_speakers es
		JOIN speakers s ON s.id = es.speaker_id
		ORDER BY es.event_id, s.id;
	`

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query event speakers: %w", err)
	}
	defer rows.Close()

	speakers := make(map[int64][]models.EventSpeakerResponse)

	for rows.Next() {
		var eventID int64
		var speaker models.EventSpeakerResponse

		if err := rows.Scan(
			&eventID,
			&speaker.ID,
			&speaker.FullName,
			&speaker.Email,
			&speaker.Photo,
			&speaker.Institution,
			&speaker.Position,
			&speaker.Biography,
			&speaker.ParticipationRole,
		); err != nil {
			return nil, fmt.Errorf("scan event speaker: %w", err)
		}

		speakers[eventID] = append(speakers[eventID], speaker)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate event speakers: %w", err)
	}

	return speakers, nil
}

func (r *EventRepository) getEventSpeakers(ctx context.Context, eventID int64) ([]models.EventSpeakerResponse, error) {
	query := `
		SELECT
			s.id,
			s.full_name,
			s.email,
			s.photo,
			s.institution,
			s.position,
			s.biography,
			es.participation_role
		FROM event_speakers es
		JOIN speakers s ON s.id = es.speaker_id
		WHERE es.event_id = $1
		ORDER BY s.id;
	`

	rows, err := r.DB.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, fmt.Errorf("query event speakers: %w", err)
	}
	defer rows.Close()

	speakers := make([]models.EventSpeakerResponse, 0)

	for rows.Next() {
		var speaker models.EventSpeakerResponse

		if err := rows.Scan(
			&speaker.ID,
			&speaker.FullName,
			&speaker.Email,
			&speaker.Photo,
			&speaker.Institution,
			&speaker.Position,
			&speaker.Biography,
			&speaker.ParticipationRole,
		); err != nil {
			return nil, fmt.Errorf("scan event speaker: %w", err)
		}

		speakers = append(speakers, speaker)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate event speakers: %w", err)
	}

	return speakers, nil
}

func (r *EventRepository) GetAllEvents(ctx context.Context, userRole string) ([]models.EventResponse, error) {
	query := `
		SELECT
			e.id,
			e.category_id,
			c.name,
			e.organizer,
			e.title,
			e.theme,
			e.description,
			e.starts_at,
			e.ends_at,
			e.location,
			e.capacity,
			e.status,
			e.created_at
		FROM events e
		JOIN categories c ON c.id = e.category_id
		WHERE
			$1 IN ('committee', 'admin')
			OR e.status IN ('published', 'completed')
		ORDER BY e.starts_at ASC;
	`

	rows, err := r.DB.QueryContext(ctx, query, userRole)
	if err != nil {
		return nil, fmt.Errorf("query events: %w", err)
	}
	defer rows.Close()

	events := make([]models.EventResponse, 0)

	for rows.Next() {
		var event models.EventResponse

		if err := rows.Scan(
			&event.ID,
			&event.CategoryID,
			&event.CategoryName,
			&event.Organizer,
			&event.Title,
			&event.Theme,
			&event.Description,
			&event.StartsAt,
			&event.EndsAt,
			&event.Location,
			&event.Capacity,
			&event.Status,
			&event.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}

		event.Speakers = make([]models.EventSpeakerResponse, 0)
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events: %w", err)
	}

	allSpeakers, err := r.getAllEventSpeakers(ctx)
	if err != nil {
		return nil, err
	}

	for i := range events {
		if speakers, ok := allSpeakers[events[i].ID]; ok {
			events[i].Speakers = speakers
		}
	}

	return events, nil
}

func (r *EventRepository) GetEventByID(ctx context.Context, eventID int64, userRole string) (models.EventResponse, error) {
	query := `
		SELECT
			e.id,
			e.category_id,
			c.name,
			e.organizer,
			e.title,
			e.theme,
			e.description,
			e.starts_at,
			e.ends_at,
			e.location,
			e.capacity,
			e.status,
			e.created_at
		FROM events e
		JOIN categories c ON c.id = e.category_id
		WHERE
			e.id = $1
			AND (
				$2 IN ('committee', 'admin')
				OR e.status IN ('published', 'completed')
			);
	`

	var event models.EventResponse

	err := r.DB.QueryRowContext(
		ctx,
		query,
		eventID,
		userRole,
	).Scan(
		&event.ID,
		&event.CategoryID,
		&event.CategoryName,
		&event.Organizer,
		&event.Title,
		&event.Theme,
		&event.Description,
		&event.StartsAt,
		&event.EndsAt,
		&event.Location,
		&event.Capacity,
		&event.Status,
		&event.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return event, sql.ErrNoRows
		}

		return event, fmt.Errorf("get event: %w", err)
	}

	event.Speakers, err = r.getEventSpeakers(ctx, eventID)
	if err != nil {
		return event, fmt.Errorf("get event speakers: %w", err)
	}

	return event, nil
}

func (r *EventRepository) UpdateEvent(
	ctx context.Context,
	eventID int64,
	userID string,
	req models.UpdateEventRequest,
) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update event transaction: %w", err)
	}
	defer tx.Rollback()

	var (
		currentStartsAt time.Time
		currentEndsAt   time.Time
		currentCapacity sql.NullInt64
		createdBy       string
	)

	err = tx.QueryRowContext(ctx, `
        SELECT
            starts_at,
            ends_at,
            capacity,
            created_by
        FROM events
        WHERE id = $1
        FOR UPDATE
    `, eventID).Scan(
		&currentStartsAt,
		&currentEndsAt,
		&currentCapacity,
		&createdBy,
	)

	if err != nil {
		return err
	}

	if createdBy != userID {
		return models.ErrEventNotOwned
	}

	newStartsAt := currentStartsAt
	newEndsAt := currentEndsAt

	if req.StartsAt != nil {
		newStartsAt = *req.StartsAt
	}

	if req.EndsAt != nil {
		newEndsAt = *req.EndsAt
	}

	if !newEndsAt.After(newStartsAt) {
		return fmt.Errorf("event end time must be after start time")
	}

	if req.Capacity != nil {
		var activeRegistrations int64

		err = tx.QueryRowContext(ctx, `
            SELECT COUNT(*)
            FROM registrations
            WHERE event_id = $1
              AND status IN ('pending', 'accepted')
        `, eventID).Scan(&activeRegistrations)

		if err != nil {
			return fmt.Errorf("count active registrations: %w", err)
		}

		if int64(*req.Capacity) < activeRegistrations {
			return models.ErrEventCapacityBelowRegistrations
		}
	}

	var (
		sets []string
		args []any
	)

	addField := func(column string, value any) {
		args = append(args, value)
		sets = append(
			sets,
			fmt.Sprintf("%s = $%d", column, len(args)),
		)
	}

	if req.CategoryID != nil {
		addField("category_id", *req.CategoryID)
	}

	if req.Title != nil {
		addField("title", *req.Title)
	}

	if req.Organizer != nil {
		addField("organizer", *req.Organizer)
	}

	if req.Theme != nil {
		addField("theme", *req.Theme)
	}

	if req.Description != nil {
		addField("description", *req.Description)
	}

	if req.StartsAt != nil {
		addField("starts_at", *req.StartsAt)
	}

	if req.EndsAt != nil {
		addField("ends_at", *req.EndsAt)
	}

	if req.Location != nil {
		addField("location", *req.Location)
	}

	if req.Capacity != nil {
		addField("capacity", *req.Capacity)
	}

	if len(sets) == 0 {
		return fmt.Errorf("at least one field must be provided")
	}

	args = append(args, eventID)

	query := fmt.Sprintf(`
        UPDATE events
        SET %s,
            updated_at = NOW()
        WHERE id = $%d
    `, strings.Join(sets, ", "), len(args))

	_, err = tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update event: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update event transaction: %w", err)
	}

	return nil
}

func (r *EventRepository) DeleteEvent(ctx context.Context, eventID int64, userID string) error {
	result, err := r.DB.ExecContext(ctx, `
        DELETE FROM events
        WHERE id = $1 AND created_by = $2
    `, eventID, userID)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		var exists bool

		err := r.DB.QueryRowContext(ctx, `
            SELECT EXISTS (
                SELECT 1 FROM events WHERE id = $1
            )
        `, eventID).Scan(&exists)

		if err != nil {
			return err
		}

		if !exists {
			return sql.ErrNoRows
		}

		return models.ErrEventNotOwned
	}

	return nil
}

func (r *EventRepository) CompleteEvent(ctx context.Context, eventID int64) error {
	result, err := r.DB.ExecContext(ctx, `
        UPDATE events
        SET status = 'completed'
        WHERE id = $1
          AND status IN ('draft', 'published')
    `, eventID)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		var status string

		err := r.DB.QueryRowContext(ctx, `
            SELECT status
            FROM events
            WHERE id = $1
        `, eventID).Scan(&status)

		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows
		}

		if err != nil {
			return err
		}

		if status == "completed" {
			return models.ErrEventAlreadyCompleted
		}

		if status == "cancelled" {
			return models.ErrEventCancelled
		}
	}

	return nil
}

func (r *EventRepository) UpdateEventStatus(
	ctx context.Context,
	eventID int64,
	userID string,
	userRole string,
	newStatus string,
) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update event status transaction: %w", err)
	}
	defer tx.Rollback()

	var (
		currentStatus string
		createdBy     string
	)

	err = tx.QueryRowContext(ctx, `
        SELECT status, created_by
        FROM events
        WHERE id = $1
        FOR UPDATE
    `, eventID).Scan(&currentStatus, &createdBy)

	if err != nil {
		return err
	}

	if currentStatus == "completed" || currentStatus == "cancelled" {
		return models.ErrInvalidStatusTransition
	}

	if newStatus == "completed" {
		if currentStatus != "draft" && currentStatus != "published" {
			return models.ErrInvalidStatusTransition
		}
	} else {
		if createdBy != userID {
			return models.ErrEventStatusNotAllowed
		}

		allowed := false

		switch currentStatus {
		case "draft":
			allowed = newStatus == "published" ||
				newStatus == "cancelled"

		case "published":
			allowed = newStatus == "cancelled"
		}

		if !allowed {
			return models.ErrInvalidStatusTransition
		}
	}

	_, err = tx.ExecContext(ctx, `
        UPDATE events
        SET status = $1,
            updated_at = NOW()
        WHERE id = $2
    `, newStatus, eventID)

	if err != nil {
		return fmt.Errorf("update event status: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit event status transaction: %w", err)
	}

	return nil
}
