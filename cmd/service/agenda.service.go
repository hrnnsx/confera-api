package service

import (
	"context"
	"errors"
	"strings"

	"confera/cmd/models"
	"confera/cmd/repository"
)

var (
	ErrInvalidAgendaID       = errors.New("invalid agenda id")
	ErrInvalidAgendaInput    = errors.New("invalid agenda input")
	ErrInvalidAgendaDuration = errors.New("agenda end time must be after start time")
	ErrInvalidAgendaTitle    = errors.New("agenda title cannot be empty")
	ErrInvalidAgendaSession  = errors.New("invalid agenda session")
)

type AgendaService struct {
	AgendaRepo *repository.AgendaRepository
}

func NewAgendaService(repo *repository.AgendaRepository) *AgendaService {
	return &AgendaService{
		AgendaRepo: repo,
	}
}

func (s *AgendaService) CreateAgenda(
	ctx context.Context,
	eventID int64,
	userID string,
	userRole string,
	req models.CreateAgendaRequest,
) (int64, error) {
	if eventID <= 0 || strings.TrimSpace(userID) == "" {
		return 0, ErrInvalidAgendaInput
	}

	if userRole != "committee" {
		return 0, models.ErrEventStatusNotAllowed
	}

	if strings.TrimSpace(req.Title) == "" {
		return 0, ErrInvalidAgendaTitle
	}

	if !req.EndsAt.After(req.StartsAt) {
		return 0, ErrInvalidAgendaDuration
	}

	if req.SessionID != nil && *req.SessionID <= 0 {
		return 0, ErrInvalidAgendaSession
	}

	req.Title = strings.TrimSpace(req.Title)

	return s.AgendaRepo.CreateAgenda(ctx, eventID, userID, req)
}

func (s *AgendaService) GetAgendasByEvent(
	ctx context.Context,
	eventID int64,
) ([]models.AgendaResponse, error) {
	if eventID <= 0 {
		return nil, ErrInvalidAgendaID
	}

	return s.AgendaRepo.GetAgendasByEvent(ctx, eventID)
}

func (s *AgendaService) GetAgendaByID(
	ctx context.Context,
	agendaID int64,
) (models.AgendaResponse, error) {
	if agendaID <= 0 {
		return models.AgendaResponse{}, ErrInvalidAgendaID
	}

	return s.AgendaRepo.GetAgendaByID(ctx, agendaID)
}

func (s *AgendaService) UpdateAgenda(
	ctx context.Context,
	eventID int64,
	agendaID int64,
	userID string,
	userRole string,
	req models.UpdateAgendaRequest,
) error {
	if eventID <= 0 || agendaID <= 0 || strings.TrimSpace(userID) == "" {
		return ErrInvalidAgendaInput
	}

	if userRole != "committee" {
		return models.ErrEventStatusNotAllowed
	}

	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return ErrInvalidAgendaTitle
		}
		req.Title = &trimmed
	}

	current, err := s.AgendaRepo.GetAgendaByID(ctx, agendaID)
	if err != nil {
		return err
	}

	if current.EventID != eventID {
		return errors.New("agenda does not belong to event")
	}

	startsAt := current.StartsAt
	endsAt := current.EndsAt

	if req.StartsAt != nil {
		startsAt = *req.StartsAt
	}

	if req.EndsAt != nil {
		endsAt = *req.EndsAt
	}

	if !endsAt.After(startsAt) {
		return ErrInvalidAgendaDuration
	}

	if req.SessionID != nil && *req.SessionID <= 0 {
		return ErrInvalidAgendaSession
	}

	return s.AgendaRepo.UpdateAgenda(
		ctx,
		eventID,
		agendaID,
		userID,
		req,
	)
}

func (s *AgendaService) DeleteAgenda(
	ctx context.Context,
	eventID int64,
	agendaID int64,
	userID string,
	userRole string,
) error {
	if eventID <= 0 || agendaID <= 0 || strings.TrimSpace(userID) == "" {
		return ErrInvalidAgendaInput
	}

	if userRole != "committee" {
		return models.ErrEventStatusNotAllowed
	}

	return s.AgendaRepo.DeleteAgenda(
		ctx,
		eventID,
		agendaID,
		userID,
	)
}
