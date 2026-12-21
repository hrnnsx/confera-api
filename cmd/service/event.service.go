package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"confera/cmd/models"
	"confera/cmd/repository"
)

type EventService struct {
	EventRepo *repository.EventRepository
}

func normalizeEventComponents(
	speakers []models.CreateEventSpeakerRequest,
	sessions []models.CreateEventSessionRequest,
	agendas []models.CreateEventAgendaRequest,
) error {
	allowedRoles := map[string]bool{
		"speaker":         true,
		"moderator":       true,
		"keynote_speaker": true,
		"panelist":        true,
	}

	for i := range speakers {
		speaker := &speakers[i]

		speaker.FullName = strings.TrimSpace(speaker.FullName)
		if speaker.FullName == "" {
			return fmt.Errorf("speaker %d name is required", i)
		}

		role := strings.ToLower(strings.TrimSpace(speaker.ParticipationRole))
		if role == "" {
			role = "speaker"
		}

		if !allowedRoles[role] {
			return fmt.Errorf("invalid speaker participation role: %s", role)
		}

		speaker.ParticipationRole = role

		if speaker.Email != nil {
			value := strings.TrimSpace(*speaker.Email)
			speaker.Email = &value
		}

		if speaker.Photo != nil {
			value := strings.TrimSpace(*speaker.Photo)
			speaker.Photo = &value
		}

		if speaker.Institution != nil {
			value := strings.TrimSpace(*speaker.Institution)
			speaker.Institution = &value
		}

		if speaker.Position != nil {
			value := strings.TrimSpace(*speaker.Position)
			speaker.Position = &value
		}

		if speaker.Biography != nil {
			value := strings.TrimSpace(*speaker.Biography)
			speaker.Biography = &value
		}
	}

	for i := range sessions {
		session := &sessions[i]

		session.Title = strings.TrimSpace(session.Title)
		if session.Title == "" {
			return fmt.Errorf("session %d title is required", i)
		}

		if session.StartsAt.IsZero() || session.EndsAt.IsZero() {
			return fmt.Errorf("session %d start and end time are required", i)
		}

		if !session.EndsAt.After(session.StartsAt) {
			return fmt.Errorf("session %d end time must be after start time", i)
		}

		usedSpeakerIndexes := make(map[int]bool)

		for _, speakerIndex := range session.SpeakerIndexes {
			if speakerIndex < 0 || speakerIndex >= len(speakers) {
				return fmt.Errorf(
					"session %d contains invalid speaker index: %d",
					i,
					speakerIndex,
				)
			}

			if usedSpeakerIndexes[speakerIndex] {
				return fmt.Errorf(
					"session %d contains duplicate speaker index: %d",
					i,
					speakerIndex,
				)
			}

			usedSpeakerIndexes[speakerIndex] = true
		}

		if session.Description != nil {
			value := strings.TrimSpace(*session.Description)
			session.Description = &value
		}

		if session.Location != nil {
			value := strings.TrimSpace(*session.Location)
			session.Location = &value
		}
	}

	for i := range agendas {
		agenda := &agendas[i]

		agenda.Title = strings.TrimSpace(agenda.Title)
		if agenda.Title == "" {
			return fmt.Errorf("agenda %d title is required", i)
		}

		if agenda.StartsAt.IsZero() || agenda.EndsAt.IsZero() {
			return fmt.Errorf("agenda %d start and end time are required", i)
		}

		if !agenda.EndsAt.After(agenda.StartsAt) {
			return fmt.Errorf("agenda %d end time must be after start time", i)
		}

		if agenda.SessionIndex != nil {
			if *agenda.SessionIndex < 0 || *agenda.SessionIndex >= len(sessions) {
				return fmt.Errorf(
					"agenda %d contains invalid session index: %d",
					i,
					*agenda.SessionIndex,
				)
			}
		}

		if agenda.Description != nil {
			value := strings.TrimSpace(*agenda.Description)
			agenda.Description = &value
		}
	}

	return nil
}

func (s *EventService) CreateEvent(ctx context.Context, req models.CreateEventRequest, userID string) (int64, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return 0, fmt.Errorf("user ID is required")
	}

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

	if req.StartsAt.IsZero() || req.EndsAt.IsZero() {
		return 0, fmt.Errorf("event start and end time are required")
	}

	if !req.EndsAt.After(req.StartsAt) {
		return 0, fmt.Errorf("event end time must be after start time")
	}

	if req.Capacity != nil && *req.Capacity <= 0 {
		return 0, fmt.Errorf("event capacity must be greater than zero")
	}

	if err := normalizeEventComponents(
		req.Speakers,
		req.Sessions,
		req.Agendas,
	); err != nil {
		return 0, err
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

func (s *EventService) UpdateEvent(ctx context.Context, eventID int64, userID string, req models.UpdateEventRequest) error {
	userID = strings.TrimSpace(userID)

	if eventID <= 0 {
		return fmt.Errorf("invalid event ID")
	}

	if userID == "" {
		return fmt.Errorf("user ID is required")
	}

	hasUpdates := false

	if req.CategoryID != nil {
		hasUpdates = true

		if *req.CategoryID <= 0 {
			return fmt.Errorf("invalid category ID")
		}
	}

	if req.Title != nil {
		hasUpdates = true
		*req.Title = strings.TrimSpace(*req.Title)

		if *req.Title == "" {
			return fmt.Errorf("event title is required")
		}
	}

	if req.Organizer != nil {
		hasUpdates = true
		*req.Organizer = strings.TrimSpace(*req.Organizer)

		if *req.Organizer == "" {
			return fmt.Errorf("organizer is required")
		}
	}

	if req.Theme != nil {
		hasUpdates = true
		*req.Theme = strings.TrimSpace(*req.Theme)
	}

	if req.Description != nil {
		hasUpdates = true
		*req.Description = strings.TrimSpace(*req.Description)
	}

	if req.Location != nil {
		hasUpdates = true
		*req.Location = strings.TrimSpace(*req.Location)
	}

	if req.StartsAt != nil {
		hasUpdates = true

		if req.StartsAt.IsZero() {
			return fmt.Errorf("invalid event start time")
		}
	}

	if req.EndsAt != nil {
		hasUpdates = true

		if req.EndsAt.IsZero() {
			return fmt.Errorf("invalid event end time")
		}
	}

	if req.StartsAt != nil && req.EndsAt != nil {
		if !req.EndsAt.After(*req.StartsAt) {
			return fmt.Errorf("event end time must be after start time")
		}
	}

	if req.Capacity != nil {
		hasUpdates = true

		if *req.Capacity <= 0 {
			return fmt.Errorf("event capacity must be greater than zero")
		}
	}

	componentsProvided := req.Speakers != nil ||
		req.Sessions != nil ||
		req.Agendas != nil

	if componentsProvided {
		if req.Speakers == nil ||
			req.Sessions == nil ||
			req.Agendas == nil {
			return fmt.Errorf("speakers, sessions, and agendas must be provided together")
		}

		hasUpdates = true

		if err := normalizeEventComponents(
			*req.Speakers,
			*req.Sessions,
			*req.Agendas,
		); err != nil {
			return err
		}
	}

	if !hasUpdates {
		return fmt.Errorf("at least one field must be provided")
	}

	return s.EventRepo.UpdateEvent(ctx, eventID, userID, req)
}

func (s *EventService) DeleteEvent(ctx context.Context, eventID int64, userID string) error {
	if eventID <= 0 {
		return fmt.Errorf("invalid event ID")
	}

	userID = strings.TrimSpace(userID)

	if userID == "" {
		return fmt.Errorf("user ID is required")
	}

	return s.EventRepo.DeleteEvent(ctx, eventID, userID)
}

func (s *EventService) CompleteEvent(ctx context.Context, eventID int64) error {
	if eventID <= 0 {
		return fmt.Errorf("invalid event ID")
	}

	return s.EventRepo.CompleteEvent(ctx, eventID)
}

func (s *EventService) UpdateEventStatus(ctx context.Context, eventID int64, userID string, userRole string, newStatus string) error {
	if eventID <= 0 {
		return errors.New("invalid event ID")
	}

	if userID == "" {
		return errors.New("user ID is required")
	}

	if userRole != "committee" {
		return errors.New("only committee can update event status")
	}

	newStatus = strings.TrimSpace(strings.ToLower(newStatus))

	allowedStatuses := map[string]bool{
		"draft":     true,
		"published": true,
		"cancelled": true,
		"completed": true,
	}

	if !allowedStatuses[newStatus] {
		return models.ErrInvalidEventStatus
	}

	return s.EventRepo.UpdateEventStatus(
		ctx,
		eventID,
		userID,
		userRole,
		newStatus,
	)
}
