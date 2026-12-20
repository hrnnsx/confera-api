package repository

import (
	"context"
	"database/sql"
	"errors"

	"confera/cmd/models"
)

type EventDocumentRepository struct {
	DB *sql.DB
}

func (r *EventDocumentRepository) Create(
	ctx context.Context,
	eventID int64,
	userID string,
	title string,
	description *string,
	filePath string,
) (*models.EventDocumentResponse, error) {
	var document models.EventDocumentResponse

	err := r.DB.QueryRowContext(ctx, `
		INSERT INTO public.event_documents (
			event_id,
			uploaded_by,
			title,
			description,
			file_path
		)
		SELECT
			e.id,
			$2,
			$3,
			$4,
			$5
		FROM public.events e
		WHERE e.id = $1
		  AND e.created_by = $2
		RETURNING
			id,
			event_id,
			uploaded_by,
			title,
			description,
			file_path,
			created_at
	`,
		eventID,
		userID,
		title,
		description,
		filePath,
	).Scan(
		&document.ID,
		&document.EventID,
		&document.UploadedBy,
		&document.Title,
		&document.Description,
		&document.FilePath,
		&document.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &document, nil
}

func (r *EventDocumentRepository) GetByEventID(
	ctx context.Context,
	eventID int64,
	userID string,
	userRole string,
) ([]models.EventDocumentResponse, error) {
	var exists bool

	err := r.DB.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.events e
			WHERE e.id = $1
			  AND (
				$3 = 'admin'
				OR ($3 = 'committee' AND e.created_by = $2)
				OR (
					$3 = 'participant'
					AND e.status IN ('published', 'completed')
				)
			  )
		)
	`, eventID, userID, userRole).Scan(&exists)

	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, sql.ErrNoRows
	}

	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			id,
			event_id,
			uploaded_by,
			title,
			description,
			file_path,
			created_at
		FROM public.event_documents
		WHERE event_id = $1
		ORDER BY created_at DESC, id DESC
	`, eventID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	documents := make([]models.EventDocumentResponse, 0)

	for rows.Next() {
		var document models.EventDocumentResponse

		err := rows.Scan(
			&document.ID,
			&document.EventID,
			&document.UploadedBy,
			&document.Title,
			&document.Description,
			&document.FilePath,
			&document.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		documents = append(documents, document)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return documents, nil
}

func (r *EventDocumentRepository) GetAccessibleDocument(
	ctx context.Context,
	documentID int64,
	userID string,
	userRole string,
) (*models.EventDocumentResponse, error) {
	var document models.EventDocumentResponse

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			d.id,
			d.event_id,
			d.uploaded_by,
			d.title,
			d.description,
			d.file_path,
			d.created_at
		FROM public.event_documents d
		JOIN public.events e ON e.id = d.event_id
		WHERE d.id = $1
		  AND (
			$3 = 'admin'
			OR ($3 = 'committee' AND e.created_by = $2)
			OR (
				$3 = 'participant'
				AND e.status IN ('published', 'completed')
			)
		  )
	`, documentID, userID, userRole).Scan(
		&document.ID,
		&document.EventID,
		&document.UploadedBy,
		&document.Title,
		&document.Description,
		&document.FilePath,
		&document.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}

	if err != nil {
		return nil, err
	}

	return &document, nil
}

func (r *EventDocumentRepository) Delete(
	ctx context.Context,
	documentID int64,
	userID string,
) (string, error) {
	var filePath string

	err := r.DB.QueryRowContext(ctx, `
		DELETE FROM public.event_documents d
		USING public.events e
		WHERE d.event_id = e.id
		  AND d.id = $1
		  AND e.created_by = $2
		RETURNING d.file_path
	`, documentID, userID).Scan(&filePath)

	return filePath, err
}
