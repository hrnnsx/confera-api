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

	err = tx.QueryRowContext(ctx, `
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
		RETURNING id
	`,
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

	speakerIDs := make([]int64, len(req.Speakers))

	for i, speaker := range req.Speakers {
		var speakerID int64

		err = tx.QueryRowContext(ctx, `
			INSERT INTO speakers (
				full_name,
				email,
				photo,
				institution,
				position,
				biography
			)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`,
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

		speakerIDs[i] = speakerID

		participationRole := speaker.ParticipationRole
		if participationRole == "" {
			participationRole = "speaker"
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO event_speakers (
				event_id,
				speaker_id,
				participation_role
			)
			VALUES ($1, $2, $3)
		`,
			eventID,
			speakerID,
			participationRole,
		)

		if err != nil {
			return 0, fmt.Errorf("assign speaker to event: %w", err)
		}
	}

	sessionIDs := make([]int64, len(req.Sessions))

	for i, session := range req.Sessions {
		var sessionID int64

		err = tx.QueryRowContext(ctx, `
			INSERT INTO sessions (
				event_id,
				title,
				description,
				starts_at,
				ends_at,
				location
			)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`,
			eventID,
			session.Title,
			session.Description,
			session.StartsAt,
			session.EndsAt,
			session.Location,
		).Scan(&sessionID)

		if err != nil {
			return 0, fmt.Errorf("create session: %w", err)
		}

		sessionIDs[i] = sessionID

		for _, speakerIndex := range session.SpeakerIndexes {
			speakerID := speakerIDs[speakerIndex]

			participationRole := req.Speakers[speakerIndex].ParticipationRole
			if participationRole == "" {
				participationRole = "speaker"
			}

			_, err = tx.ExecContext(ctx, `
				INSERT INTO session_speakers (
					session_id,
					speaker_id,
					participation_role
				)
				VALUES ($1, $2, $3)
			`,
				sessionID,
				speakerID,
				participationRole,
			)

			if err != nil {
				return 0, fmt.Errorf("assign speaker to session: %w", err)
			}
		}
	}

	for _, agenda := range req.Agendas {
		var sessionID any

		if agenda.SessionIndex != nil {
			sessionID = sessionIDs[*agenda.SessionIndex]
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO event_agendas (
				event_id,
				session_id,
				title,
				description,
				starts_at,
				ends_at
			)
			VALUES ($1, $2, $3, $4, $5, $6)
		`,
			eventID,
			sessionID,
			agenda.Title,
			agenda.Description,
			agenda.StartsAt,
			agenda.EndsAt,
		)

		if err != nil {
			return 0, fmt.Errorf("create agenda: %w", err)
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
		ORDER BY es.event_id, s.id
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
		ORDER BY s.id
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

func (r *EventRepository) getEventSessions(ctx context.Context, eventID int64) ([]models.SessionResponse, error) {
	query := `
		SELECT
			id,
			event_id,
			title,
			description,
			starts_at,
			ends_at,
			location,
			created_at,
			updated_at
		FROM sessions
		WHERE event_id = $1
		ORDER BY starts_at ASC, id ASC
	`

	rows, err := r.DB.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, fmt.Errorf("query event sessions: %w", err)
	}

	sessions := make([]models.SessionResponse, 0)
	sessionIndexes := make(map[int64]int)

	for rows.Next() {
		var session models.SessionResponse

		if err := rows.Scan(
			&session.ID,
			&session.EventID,
			&session.Title,
			&session.Description,
			&session.StartsAt,
			&session.EndsAt,
			&session.Location,
			&session.CreatedAt,
			&session.UpdatedAt,
		); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan event session: %w", err)
		}

		session.Speakers = make([]models.SessionSpeakerResponse, 0)
		sessionIndexes[session.ID] = len(sessions)
		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate event sessions: %w", err)
	}

	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close event session rows: %w", err)
	}

	if len(sessions) == 0 {
		return sessions, nil
	}

	speakerQuery := `
		SELECT
			ss.session_id,
			s.id,
			s.full_name,
			s.email,
			s.photo,
			s.institution,
			s.position,
			s.biography,
			ss.participation_role
		FROM session_speakers ss
		JOIN speakers s ON s.id = ss.speaker_id
		JOIN sessions se ON se.id = ss.session_id
		WHERE se.event_id = $1
		ORDER BY ss.session_id, s.id
	`

	speakerRows, err := r.DB.QueryContext(ctx, speakerQuery, eventID)
	if err != nil {
		return nil, fmt.Errorf("query session speakers: %w", err)
	}
	defer speakerRows.Close()

	for speakerRows.Next() {
		var (
			sessionID   int64
			speaker     models.SessionSpeakerResponse
			email       sql.NullString
			photo       sql.NullString
			institution sql.NullString
			position    sql.NullString
			biography   sql.NullString
		)

		if err := speakerRows.Scan(
			&sessionID,
			&speaker.ID,
			&speaker.FullName,
			&email,
			&photo,
			&institution,
			&position,
			&biography,
			&speaker.ParticipationRole,
		); err != nil {
			return nil, fmt.Errorf("scan session speaker: %w", err)
		}

		if email.Valid {
			speaker.Email = email.String
		}
		if photo.Valid {
			speaker.Photo = photo.String
		}
		if institution.Valid {
			speaker.Institution = institution.String
		}
		if position.Valid {
			speaker.Position = position.String
		}
		if biography.Valid {
			speaker.Biography = biography.String
		}

		if index, ok := sessionIndexes[sessionID]; ok {
			sessions[index].Speakers = append(sessions[index].Speakers, speaker)
		}
	}

	if err := speakerRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate session speakers: %w", err)
	}

	return sessions, nil
}

func (r *EventRepository) getEventAgendas(ctx context.Context, eventID int64) ([]models.AgendaResponse, error) {
	query := `
		SELECT
			id,
			event_id,
			session_id,
			title,
			description,
			starts_at,
			ends_at,
			created_at,
			updated_at
		FROM event_agendas
		WHERE event_id = $1
		ORDER BY starts_at ASC, id ASC
	`

	rows, err := r.DB.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, fmt.Errorf("query event agendas: %w", err)
	}
	defer rows.Close()

	agendas := make([]models.AgendaResponse, 0)

	for rows.Next() {
		var (
			agenda    models.AgendaResponse
			sessionID sql.NullInt64
		)

		if err := rows.Scan(
			&agenda.ID,
			&agenda.EventID,
			&sessionID,
			&agenda.Title,
			&agenda.Description,
			&agenda.StartsAt,
			&agenda.EndsAt,
			&agenda.CreatedAt,
			&agenda.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan event agenda: %w", err)
		}

		if sessionID.Valid {
			id := sessionID.Int64
			agenda.SessionID = &id
		}

		agendas = append(agendas, agenda)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate event agendas: %w", err)
	}

	return agendas, nil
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
		ORDER BY e.starts_at ASC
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
		event.Sessions = make([]models.SessionResponse, 0)
		event.Agendas = make([]models.AgendaResponse, 0)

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
			)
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

	event.Sessions, err = r.getEventSessions(ctx, eventID)
	if err != nil {
		return event, fmt.Errorf("get event sessions: %w", err)
	}

	event.Agendas, err = r.getEventAgendas(ctx, eventID)
	if err != nil {
		return event, fmt.Errorf("get event agendas: %w", err)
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
		createdBy       string
	)

	err = tx.QueryRowContext(ctx, `
		SELECT
			starts_at,
			ends_at,
			created_by
		FROM events
		WHERE id = $1
		FOR UPDATE
	`, eventID).Scan(
		&currentStartsAt,
		&currentEndsAt,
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

	if len(sets) > 0 {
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
	}

	componentsProvided := req.Speakers != nil &&
		req.Sessions != nil &&
		req.Agendas != nil

	if componentsProvided {
		_, err = tx.ExecContext(ctx, `
			DELETE FROM session_speakers ss
			USING sessions se
			WHERE ss.session_id = se.id
			  AND se.event_id = $1
		`, eventID)
		if err != nil {
			return fmt.Errorf("delete old session speakers: %w", err)
		}

		_, err = tx.ExecContext(ctx, `
			DELETE FROM event_agendas
			WHERE event_id = $1
		`, eventID)
		if err != nil {
			return fmt.Errorf("delete old event agendas: %w", err)
		}

		_, err = tx.ExecContext(ctx, `
			DELETE FROM sessions
			WHERE event_id = $1
		`, eventID)
		if err != nil {
			return fmt.Errorf("delete old event sessions: %w", err)
		}

		_, err = tx.ExecContext(ctx, `
			WITH removed_speakers AS (
				DELETE FROM event_speakers
				WHERE event_id = $1
				RETURNING speaker_id
			)
			DELETE FROM speakers s
			USING removed_speakers rs
			WHERE s.id = rs.speaker_id
			  AND NOT EXISTS (
				SELECT 1
				FROM event_speakers es
				WHERE es.speaker_id = s.id
			  )
			  AND NOT EXISTS (
				SELECT 1
				FROM session_speakers ss
				WHERE ss.speaker_id = s.id
			  )
		`, eventID)
		if err != nil {
			return fmt.Errorf("replace old event speakers: %w", err)
		}

		speakerIDs := make([]int64, len(*req.Speakers))

		for i, speaker := range *req.Speakers {
			var speakerID int64

			err = tx.QueryRowContext(ctx, `
				INSERT INTO speakers (
					full_name,
					email,
					photo,
					institution,
					position,
					biography
				)
				VALUES ($1, $2, $3, $4, $5, $6)
				RETURNING id
			`,
				speaker.FullName,
				speaker.Email,
				speaker.Photo,
				speaker.Institution,
				speaker.Position,
				speaker.Biography,
			).Scan(&speakerID)

			if err != nil {
				return fmt.Errorf("create updated speaker: %w", err)
			}

			speakerIDs[i] = speakerID

			_, err = tx.ExecContext(ctx, `
				INSERT INTO event_speakers (
					event_id,
					speaker_id,
					participation_role
				)
				VALUES ($1, $2, $3)
			`,
				eventID,
				speakerID,
				speaker.ParticipationRole,
			)

			if err != nil {
				return fmt.Errorf("assign updated speaker to event: %w", err)
			}
		}

		sessionIDs := make([]int64, len(*req.Sessions))

		for i, session := range *req.Sessions {
			var sessionID int64

			err = tx.QueryRowContext(ctx, `
				INSERT INTO sessions (
					event_id,
					title,
					description,
					starts_at,
					ends_at,
					location
				)
				VALUES ($1, $2, $3, $4, $5, $6)
				RETURNING id
			`,
				eventID,
				session.Title,
				session.Description,
				session.StartsAt,
				session.EndsAt,
				session.Location,
			).Scan(&sessionID)

			if err != nil {
				return fmt.Errorf("create updated session: %w", err)
			}

			sessionIDs[i] = sessionID

			for _, speakerIndex := range session.SpeakerIndexes {
				speakerID := speakerIDs[speakerIndex]
				participationRole := (*req.Speakers)[speakerIndex].ParticipationRole

				_, err = tx.ExecContext(ctx, `
					INSERT INTO session_speakers (
						session_id,
						speaker_id,
						participation_role
					)
					VALUES ($1, $2, $3)
				`,
					sessionID,
					speakerID,
					participationRole,
				)

				if err != nil {
					return fmt.Errorf("assign updated speaker to session: %w", err)
				}
			}
		}

		for _, agenda := range *req.Agendas {
			var sessionID any

			if agenda.SessionIndex != nil {
				sessionID = sessionIDs[*agenda.SessionIndex]
			}

			_, err = tx.ExecContext(ctx, `
				INSERT INTO event_agendas (
					event_id,
					session_id,
					title,
					description,
					starts_at,
					ends_at
				)
				VALUES ($1, $2, $3, $4, $5, $6)
			`,
				eventID,
				sessionID,
				agenda.Title,
				agenda.Description,
				agenda.StartsAt,
				agenda.EndsAt,
			)

			if err != nil {
				return fmt.Errorf("create updated agenda: %w", err)
			}
		}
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
