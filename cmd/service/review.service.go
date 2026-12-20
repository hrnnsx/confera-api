package service

import (
	"context"
	"strings"

	"confera/cmd/models"
	"confera/cmd/repository"
)

type ReviewService struct {
	ReviewRepo *repository.ReviewRepository
}

func (s *ReviewService) CreateReview(
	ctx context.Context,
	userID string,
	req models.CreateReviewRequest,
) (*models.ReviewResponse, error) {
	if userID == "" || req.RegistrationID <= 0 {
		return nil, models.ErrInvalidReview
	}

	if req.Rating < 1 || req.Rating > 5 {
		return nil, models.ErrInvalidReview
	}

	if req.Comment != nil {
		comment := strings.TrimSpace(*req.Comment)
		req.Comment = &comment
	}

	return s.ReviewRepo.CreateReview(ctx, userID, req)
}

func (s *ReviewService) GetMyReviews(
	ctx context.Context,
	userID string,
) ([]models.ReviewResponse, error) {
	if userID == "" {
		return nil, models.ErrInvalidReview
	}

	return s.ReviewRepo.GetMyReviews(ctx, userID)
}

func (s *ReviewService) GetEventReviews(
	ctx context.Context,
	eventID int64,
	userID string,
) ([]models.ReviewResponse, error) {
	if eventID <= 0 || userID == "" {
		return nil, models.ErrInvalidReview
	}

	return s.ReviewRepo.GetEventReviews(ctx, eventID, userID)
}

func (s *ReviewService) UpdateReview(
	ctx context.Context,
	reviewID int64,
	userID string,
	req models.UpdateReviewRequest,
) (*models.ReviewResponse, error) {
	if reviewID <= 0 || userID == "" {
		return nil, models.ErrInvalidReview
	}

	if req.Rating == nil && req.Comment == nil {
		return nil, models.ErrInvalidReview
	}

	if req.Rating != nil && (*req.Rating < 1 || *req.Rating > 5) {
		return nil, models.ErrInvalidReview
	}

	if req.Comment != nil {
		comment := strings.TrimSpace(*req.Comment)
		req.Comment = &comment
	}

	return s.ReviewRepo.UpdateReview(ctx, reviewID, userID, req)
}

func (s *ReviewService) DeleteReview(
	ctx context.Context,
	reviewID int64,
	userID string,
) error {
	if reviewID <= 0 || userID == "" {
		return models.ErrInvalidReview
	}

	return s.ReviewRepo.DeleteReview(ctx, reviewID, userID)
}
