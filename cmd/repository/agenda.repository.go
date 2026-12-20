package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"confera/cmd/models"
)

type AgendaRepository struct {
	DB *sql.DB
}

func (r *AgendaRepository) CreateAgenda(
	ctx context.Context,
	eventID int64,
	userID string,
	req models.CreateAgendaRequest,
) (int64, error) {
	if err := ensureEventOwnership(ctx, r.DB, eventID, userID); err != nil {
		return 0, err
	}

	var sessionID any

	if req.SessionID != nil {
		sessionID = *req.SessionID
	}

	var agendaID int64

	err := r.DB.QueryRowContext(ctx, `
		INSERT INTO event_agendas (
			event_id,
			session_id,
			title,
			description,
			starts_at,
			ends_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`,
		eventID,
		sessionID,
		req.Title,
		req.Description,
		req.StartsAt,
		req.EndsAt,
	).Scan(&agendaID)

	if err != nil {
		return 0, fmt.Errorf("create agenda: %w", err)
	}

	return agendaID, nil
}

func (r *AgendaRepository) GetAgendasByEvent(
	ctx context.Context,
	eventID int64,
) ([]models.AgendaResponse, error) {
	rows, err := r.DB.QueryContext(ctx, `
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
	`, eventID)

	if err != nil {
		return nil, fmt.Errorf("query agendas: %w", err)
	}
	defer rows.Close()

	agendas := make([]models.AgendaResponse, 0)

	for rows.Next() {
		var agenda models.AgendaResponse
		var sessionID sql.NullInt64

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
			return nil, fmt.Errorf("scan agenda: %w", err)
		}

		if sessionID.Valid {
			agenda.SessionID = &sessionID.Int64
		}

		agendas = append(agendas, agenda)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate agendas: %w", err)
	}

	return agendas, nil
}

func (r *AgendaRepository) GetAgendaByID(
	ctx context.Context,
	agendaID int64,
) (models.AgendaResponse, error) {
	var agenda models.AgendaResponse
	var sessionID sql.NullInt64

	err := r.DB.QueryRowContext(ctx, `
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
		WHERE id = $1
	`, agendaID).Scan(
		&agenda.ID,
		&agenda.EventID,
		&sessionID,
		&agenda.Title,
		&agenda.Description,
		&agenda.StartsAt,
		&agenda.EndsAt,
		&agenda.CreatedAt,
		&agenda.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return agenda, sql.ErrNoRows
	}
	if err != nil {
		return agenda, fmt.Errorf("get agenda: %w", err)
	}

	if sessionID.Valid {
		agenda.SessionID = &sessionID.Int64
	}

	return agenda, nil
}

func (r *AgendaRepository) UpdateAgenda(
	ctx context.Context,
	eventID int64,
	agendaID int64,
	userID string,
	req models.UpdateAgendaRequest,
) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update agenda transaction: %w", err)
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

	if req.SessionID != nil {
		addField("session_id", *req.SessionID)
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

	if len(sets) == 0 {
		var exists bool

		err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM event_agendas
				WHERE id = $1 AND event_id = $2
			)
		`, agendaID, eventID).Scan(&exists)

		if err != nil {
			return err
		}
		if !exists {
			return sql.ErrNoRows
		}

		return nil
	}

	args = append(args, agendaID, eventID)

	query := fmt.Sprintf(`
		UPDATE event_agendas
		SET %s
		WHERE id = $%d
		  AND event_id = $%d
	`, strings.Join(sets, ", "), len(args)-1, len(args))

	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update agenda: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update agenda transaction: %w", err)
	}

	return nil
}

func (r *AgendaRepository) DeleteAgenda(
	ctx context.Context,
	eventID int64,
	agendaID int64,
	userID string,
) error {
	if err := ensureEventOwnership(ctx, r.DB, eventID, userID); err != nil {
		return err
	}

	result, err := r.DB.ExecContext(ctx, `
		DELETE FROM event_agendas
		WHERE id = $1
		  AND event_id = $2
	`, agendaID, eventID)

	if err != nil {
		return fmt.Errorf("delete agenda: %w", err)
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
