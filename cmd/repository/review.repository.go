package repository

import (
	"context"
	"database/sql"
	"strings"

	"confera/cmd/models"
)

type ReviewRepository struct {
	DB *sql.DB
}

func scanReview(row interface {
	Scan(dest ...any) error
}) (*models.ReviewResponse, error) {
	var review models.ReviewResponse
	var comment sql.NullString

	err := row.Scan(
		&review.ID,
		&review.RegistrationID,
		&review.EventID,
		&review.EventTitle,
		&review.ParticipantName,
		&review.Rating,
		&comment,
		&review.CreatedAt,
		&review.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if comment.Valid {
		review.Comment = &comment.String
	}

	return &review, nil
}

func (r *ReviewRepository) CreateReview(
	ctx context.Context,
	userID string,
	req models.CreateReviewRequest,
) (*models.ReviewResponse, error) {
	var eventStatus string

	err := r.DB.QueryRowContext(
		ctx,
		`
		SELECT e.status
		FROM public.registrations r
		JOIN public.events e ON e.id = r.event_id
		WHERE r.id = $1
		  AND r.user_id = $2
		  AND r.status = 'accepted'
		`,
		req.RegistrationID,
		userID,
	).Scan(&eventStatus)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrRegistrationNotFound
		}
		return nil, err
	}

	if eventStatus != "completed" {
		return nil, models.ErrEventNotCompleted
	}

	var reviewID int64

	err = r.DB.QueryRowContext(
		ctx,
		`
		INSERT INTO public.reviews (
			registration_id,
			rating,
			comment
		)
		VALUES ($1, $2, $3)
		ON CONFLICT (registration_id) DO NOTHING
		RETURNING id
		`,
		req.RegistrationID,
		req.Rating,
		nullableReviewComment(req.Comment),
	).Scan(&reviewID)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrReviewAlreadyExists
		}
		return nil, err
	}

	return r.getReviewByID(ctx, reviewID)
}

func (r *ReviewRepository) GetMyReviews(
	ctx context.Context,
	userID string,
) ([]models.ReviewResponse, error) {
	rows, err := r.DB.QueryContext(
		ctx,
		`
		SELECT
			rv.id,
			rv.registration_id,
			e.id,
			e.title,
			p.full_name,
			rv.rating,
			rv.comment,
			rv.created_at,
			rv.updated_at
		FROM public.reviews rv
		JOIN public.registrations rg
			ON rg.id = rv.registration_id
		JOIN public.events e
			ON e.id = rg.event_id
		JOIN public.profiles p
			ON p.id = rg.user_id
		WHERE rg.user_id = $1
		ORDER BY rv.created_at DESC
		`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviews := make([]models.ReviewResponse, 0)

	for rows.Next() {
		review, err := scanReview(rows)
		if err != nil {
			return nil, err
		}

		reviews = append(reviews, *review)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reviews, nil
}

func (r *ReviewRepository) GetEventReviews(
	ctx context.Context,
	eventID int64,
	userID string,
) ([]models.ReviewResponse, error) {
	var isOwner bool

	err := r.DB.QueryRowContext(
		ctx,
		`
		SELECT EXISTS (
			SELECT 1
			FROM public.events
			WHERE id = $1
			  AND created_by = $2
		)
		`,
		eventID,
		userID,
	).Scan(&isOwner)

	if err != nil {
		return nil, err
	}

	if !isOwner {
		return nil, models.ErrReviewNotAllowed
	}

	rows, err := r.DB.QueryContext(
		ctx,
		`
		SELECT
			rv.id,
			rv.registration_id,
			e.id,
			e.title,
			p.full_name,
			rv.rating,
			rv.comment,
			rv.created_at,
			rv.updated_at
		FROM public.reviews rv
		JOIN public.registrations rg
			ON rg.id = rv.registration_id
		JOIN public.events e
			ON e.id = rg.event_id
		JOIN public.profiles p
			ON p.id = rg.user_id
		WHERE e.id = $1
		ORDER BY rv.created_at DESC
		`,
		eventID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviews := make([]models.ReviewResponse, 0)

	for rows.Next() {
		review, err := scanReview(rows)
		if err != nil {
			return nil, err
		}

		reviews = append(reviews, *review)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reviews, nil
}

func (r *ReviewRepository) UpdateReview(
	ctx context.Context,
	reviewID int64,
	userID string,
	req models.UpdateReviewRequest,
) (*models.ReviewResponse, error) {
	var rating any
	if req.Rating != nil {
		rating = *req.Rating
	}

	var comment any
	if req.Comment != nil {
		comment = nullableReviewComment(req.Comment)
	}

	var commentProvided bool
	if req.Comment != nil {
		commentProvided = true
	}

	review, err := scanReview(
		r.DB.QueryRowContext(
			ctx,
			`
			UPDATE public.reviews rv
			SET
				rating = COALESCE($1, rv.rating),
				comment = CASE
					WHEN $2 THEN $3
					ELSE rv.comment
				END,
				updated_at = NOW()
			FROM public.registrations rg
			JOIN public.events e
				ON e.id = rg.event_id
			JOIN public.profiles p
				ON p.id = rg.user_id
			WHERE rv.id = $4
			  AND rv.registration_id = rg.id
			  AND rg.user_id = $5
			  AND e.status = 'completed'
			RETURNING
				rv.id,
				rv.registration_id,
				e.id,
				e.title,
				p.full_name,
				rv.rating,
				rv.comment,
				rv.created_at,
				rv.updated_at
			`,
			rating,
			commentProvided,
			comment,
			reviewID,
			userID,
		),
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrReviewNotFound
		}
		return nil, err
	}

	return review, nil
}

func (r *ReviewRepository) DeleteReview(
	ctx context.Context,
	reviewID int64,
	userID string,
) error {
	result, err := r.DB.ExecContext(
		ctx,
		`
		DELETE FROM public.reviews rv
		USING public.registrations rg
		WHERE rv.id = $1
		  AND rv.registration_id = rg.id
		  AND rg.user_id = $2
		`,
		reviewID,
		userID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return models.ErrReviewNotFound
	}

	return nil
}

func (r *ReviewRepository) getReviewByID(
	ctx context.Context,
	reviewID int64,
) (*models.ReviewResponse, error) {
	review, err := scanReview(
		r.DB.QueryRowContext(
			ctx,
			`
			SELECT
				rv.id,
				rv.registration_id,
				e.id,
				e.title,
				p.full_name,
				rv.rating,
				rv.comment,
				rv.created_at,
				rv.updated_at
			FROM public.reviews rv
			JOIN public.registrations rg
				ON rg.id = rv.registration_id
			JOIN public.events e
				ON e.id = rg.event_id
			JOIN public.profiles p
				ON p.id = rg.user_id
			WHERE rv.id = $1
			`,
			reviewID,
		),
	)

	return review, err
}

func nullableReviewComment(comment *string) any {
	if comment == nil {
		return nil
	}

	value := strings.TrimSpace(*comment)
	if value == "" {
		return nil
	}

	return value
}
