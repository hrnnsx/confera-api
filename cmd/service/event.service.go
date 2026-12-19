package service

import (
	"context"
	"fmt"
	"strings"

	"confera/cmd/models"
	"confera/cmd/repository"
)

type EventService struct {
	EventRepo *repository.EventRepository
}

func (s *EventService) CreateEvent(ctx context.Context, req models.CreateEventRequest, userID string) (int64, error) {

	if req.CategoryID <= 0 {
		return 0, fmt.Errorf("invalid category ID")
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return 0, fmt.Errorf("event title is required")
	}

	if req.StartsAt.IsZero() || req.EndsAt.IsZero() {
		return 0, fmt.Errorf("event start and end dates are required")
	}

	if !req.EndsAt.After(req.StartsAt) {
		return 0, fmt.Errorf("event end date must be after start date")
	}

	if req.RegistrationFee < 0 {
		return 0, fmt.Errorf("registration fee cannot be negative")
	}

	if req.Capacity != nil && *req.Capacity <= 0 {
		return 0, fmt.Errorf("capacity must be greater than zero")
	}

	return s.EventRepo.CreateEvent(ctx, req, userID)
}

func (s *EventService) GetAllEvents(ctx context.Context) ([]models.EventResponse, error) {

	events, err := s.EventRepo.GetAllEvents(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve events: %w", err)
	}

	return events, nil
}
