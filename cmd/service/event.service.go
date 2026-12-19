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

	req.Organizer = strings.TrimSpace(req.Organizer)
	if req.Organizer == "" {
		return 0, fmt.Errorf("organizer is required")
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return 0, fmt.Errorf("event title is required")
	}

	if req.EndsAt.IsZero() || req.StartsAt.IsZero() {
		return 0, fmt.Errorf("event start and end time are required")
	}

	if !req.EndsAt.After(req.StartsAt) {
		return 0, fmt.Errorf("event end time must be after start time")
	}

	if req.Capacity != nil && *req.Capacity <= 0 {
		return 0, fmt.Errorf("event capacity must be greater than zero")
	}

	allowedRoles := map[string]bool{
		"speaker":         true,
		"moderator":       true,
		"keynote_speaker": true,
		"panelist":        true,
	}

	for i := range req.Speakers {
		req.Speakers[i].FullName = strings.TrimSpace(req.Speakers[i].FullName)

		if req.Speakers[i].FullName == "" {
			return 0, fmt.Errorf("speaker name is required")
		}

		role := strings.TrimSpace(req.Speakers[i].ParticipationRole)

		if role == "" {
			role = "speaker"
		}

		if !allowedRoles[role] {
			return 0, fmt.Errorf("invalid speaker participation role: %s", role)
		}

		req.Speakers[i].ParticipationRole = role
	}

	return s.EventRepo.CreateEvent(ctx, req, userID)
}

func (s *EventService) GetAllEvents(ctx context.Context, userRole string) ([]models.EventResponse, error) {
	return s.EventRepo.GetAllEvents(ctx, userRole)
}

func (s *EventService) GetEventByID(ctx context.Context, eventID int64, userRole string) (models.EventResponse, error) {
	if eventID <= 0 {
		return models.EventResponse{}, fmt.Errorf("invalid event ID")
	}

	return s.EventRepo.GetEventByID(ctx, eventID, userRole)
}
