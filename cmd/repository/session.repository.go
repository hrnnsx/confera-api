package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"confera/cmd/models"
)

var ErrSpeakerNotInEvent = errors.New("speaker is not assigned to event")

type SessionRepository struct {
	DB *sql.DB
}

type sessionQueryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func ensureEventOwnership(ctx context.Context, q sessionQueryRower, eventID int64, userID string) error {
	var createdBy string

	err := q.QueryRowContext(ctx, `
		SELECT created_by
		FROM events
		WHERE id = $1
	`, eventID).Scan(&createdBy)

	if errors.Is(err, sql.ErrNoRows) {
		return sql.ErrNoRows
	}
	if err != nil {
		return fmt.Errorf("check event ownership: %w", err)
	}

	if createdBy != userID {
		return models.ErrEventNotOwned
	}

	return nil
}

func (r *SessionRepository) CreateSession(
	ctx context.Context,
	eventID int64,
	userID string,
	req models.CreateSessionRequest,
) (int64, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin session transaction: %w", err)
	}
	defer tx.Rollback()

	if err := ensureEventOwnership(ctx, tx, eventID, userID); err != nil {
		return 0, err
	}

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
		req.Title,
		req.Description,
		req.StartsAt,
		req.EndsAt,
		req.Location,
	).Scan(&sessionID)

	if err != nil {
		return 0, fmt.Errorf("create session: %w", err)
	}

	for _, speaker := range req.Speakers {
		role := speaker.ParticipationRole
		if role == "" {
			role = "speaker"
		}

		result, err := tx.ExecContext(ctx, `
			INSERT INTO session_speakers (
				session_id,
				speaker_id,
				participation_role
			)
			SELECT $1, $2, $3
			WHERE EXISTS (
				SELECT 1
				FROM event_speakers
				WHERE event_id = $4
				  AND speaker_id = $2
			)
		`, sessionID, speaker.SpeakerID, role, eventID)

		if err != nil {
			return 0, fmt.Errorf("assign session speaker: %w", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("check session speaker assignment: %w", err)
		}

		if affected == 0 {
			return 0, fmt.Errorf(
				"%w: speaker_id=%d",
				ErrSpeakerNotInEvent,
				speaker.SpeakerID,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit session transaction: %w", err)
	}

	return sessionID, nil
}

func (r *SessionRepository) getSessionSpeakers(
	ctx context.Context,
	sessionID int64,
) ([]models.SessionSpeakerResponse, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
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
		WHERE ss.session_id = $1
		ORDER BY s.id
	`, sessionID)

	if err != nil {
		return nil, fmt.Errorf("query session speakers: %w", err)
	}
	defer rows.Close()

	speakers := make([]models.SessionSpeakerResponse, 0)

	for rows.Next() {
		var speaker models.SessionSpeakerResponse
		var email, photo, institution, position, biography sql.NullString

		if err := rows.Scan(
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

		speakers = append(speakers, speaker)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate session speakers: %w", err)
	}

	return speakers, nil
}

func (r *SessionRepository) GetSessionsByEvent(
	ctx context.Context,
	eventID int64,
) ([]models.SessionResponse, error) {
	rows, err := r.DB.QueryContext(ctx, `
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
	`, eventID)

	if err != nil {
		return nil, fmt.Errorf("query sessions: %w", err)
	}
	defer rows.Close()

	sessions := make([]models.SessionResponse, 0)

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
			return nil, fmt.Errorf("scan session: %w", err)
		}

		session.Speakers = make([]models.SessionSpeakerResponse, 0)
		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}

	for i := range sessions {
		speakers, err := r.getSessionSpeakers(ctx, sessions[i].ID)
		if err != nil {
			return nil, err
		}

		sessions[i].Speakers = speakers
	}

	return sessions, nil
}

func (r *SessionRepository) GetSessionByID(
	ctx context.Context,
	sessionID int64,
) (models.SessionResponse, error) {
	var session models.SessionResponse

	err := r.DB.QueryRowContext(ctx, `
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
		WHERE id = $1
	`, sessionID).Scan(
		&session.ID,
		&session.EventID,
		&session.Title,
		&session.Description,
		&session.StartsAt,
		&session.EndsAt,
		&session.Location,
		&session.CreatedAt,
		&session.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return session, sql.ErrNoRows
	}
	if err != nil {
		return session, fmt.Errorf("get session: %w", err)
	}

	session.Speakers, err = r.getSessionSpeakers(ctx, sessionID)
	if err != nil {
		return session, err
	}

	return session, nil
}

func (r *SessionRepository) UpdateSession(
	ctx context.Context,
	eventID int64,
	sessionID int64,
	userID string,
	req models.UpdateSessionRequest,
) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update session transaction: %w", err)
	}
	defer tx.Rollback()

	if err := ensureEventOwnership(ctx, tx, eventID, userID); err != nil {
		return err
	}

	var sets []string
	var args []any

	addField := func(column string, value any) {
		args = append(args, value)
		sets = append(sets, fmt.Sprintf("%s = $%d", column, len(args)))
	}

	if req.Title != nil {
		addField("title", *req.Title)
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

	if len(sets) == 0 {
		var exists bool

		err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM sessions
				WHERE id = $1 AND event_id = $2
			)
		`, sessionID, eventID).Scan(&exists)

		if err != nil {
			return err
		}
		if !exists {
			return sql.ErrNoRows
		}

		return nil
	}

	args = append(args, sessionID, eventID)

	query := fmt.Sprintf(`
		UPDATE sessions
		SET %s
		WHERE id = $%d
		  AND event_id = $%d
	`, strings.Join(sets, ", "), len(args)-1, len(args))

	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update session: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update session transaction: %w", err)
	}

	return nil
}

func (r *SessionRepository) DeleteSession(
	ctx context.Context,
	eventID int64,
	sessionID int64,
	userID string,
) error {
	if err := ensureEventOwnership(ctx, r.DB, eventID, userID); err != nil {
		return err
	}

	result, err := r.DB.ExecContext(ctx, `
		DELETE FROM sessions
		WHERE id = $1
		  AND event_id = $2
	`, sessionID, eventID)

	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *SessionRepository) AddSessionSpeaker(
	ctx context.Context,
	eventID int64,
	sessionID int64,
	userID string,
	req models.SessionSpeakerRequest,
) error {
	if err := ensureEventOwnership(ctx, r.DB, eventID, userID); err != nil {
		return err
	}

	role := req.ParticipationRole
	if role == "" {
		role = "speaker"
	}

	result, err := r.DB.ExecContext(ctx, `
		INSERT INTO session_speakers (
			session_id,
			speaker_id,
			participation_role
		)
		SELECT $1, $2, $3
		WHERE EXISTS (
			SELECT 1
			FROM sessions
			WHERE id = $1 AND event_id = $4
		)
		AND EXISTS (
			SELECT 1
			FROM event_speakers
			WHERE event_id = $4 AND speaker_id = $2
		)
	`, sessionID, req.SpeakerID, role, eventID)

	if err != nil {
		return fmt.Errorf("add session speaker: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrSpeakerNotInEvent
	}

	return nil
}

func (r *SessionRepository) RemoveSessionSpeaker(
	ctx context.Context,
	eventID int64,
	sessionID int64,
	speakerID int64,
	userID string,
) error {
	if err := ensureEventOwnership(ctx, r.DB, eventID, userID); err != nil {
		return err
	}

	result, err := r.DB.ExecContext(ctx, `
		DELETE FROM session_speakers ss
		USING sessions s
		WHERE ss.session_id = s.id
		  AND s.id = $1
		  AND s.event_id = $2
		  AND ss.speaker_id = $3
	`, sessionID, eventID, speakerID)

	if err != nil {
		return fmt.Errorf("remove session speaker: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
