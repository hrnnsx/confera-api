package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"confera/cmd/models"
	"confera/cmd/repository"
)

var (
	ErrInvalidSessionID       = errors.New("invalid session id")
	ErrInvalidSessionInput    = errors.New("invalid session input")
	ErrInvalidSessionDuration = errors.New("session end time must be after start time")
	ErrInvalidSessionTitle    = errors.New("session title cannot be empty")
	ErrInvalidSpeakerID       = errors.New("invalid speaker id")
	ErrInvalidSpeakerRole     = errors.New("invalid speaker participation role")
)

type SessionService struct {
	SessionRepo *repository.SessionRepository
}

func NewSessionService(repo *repository.SessionRepository) *SessionService {
	return &SessionService{
		SessionRepo: repo,
	}
}

func (s *SessionService) CreateSession(
	ctx context.Context,
	eventID int64,
	userID string,
	userRole string,
	req models.CreateSessionRequest,
) (int64, error) {
	if eventID <= 0 || strings.TrimSpace(userID) == "" {
		return 0, ErrInvalidSessionInput
	}

	if userRole != "committee" {
		return 0, models.ErrEventStatusNotAllowed
	}

	if strings.TrimSpace(req.Title) == "" {
		return 0, ErrInvalidSessionTitle
	}

	if !req.EndsAt.After(req.StartsAt) {
		return 0, ErrInvalidSessionDuration
	}

	for _, speaker := range req.Speakers {
		if speaker.SpeakerID <= 0 {
			return 0, ErrInvalidSpeakerID
		}

		if !isValidSessionSpeakerRole(speaker.ParticipationRole) {
			return 0, ErrInvalidSpeakerRole
		}
	}

	req.Title = strings.TrimSpace(req.Title)

	return s.SessionRepo.CreateSession(ctx, eventID, userID, req)
}

func (s *SessionService) GetSessionsByEvent(
	ctx context.Context,
	eventID int64,
) ([]models.SessionResponse, error) {
	if eventID <= 0 {
		return nil, ErrInvalidSessionID
	}

	return s.SessionRepo.GetSessionsByEvent(ctx, eventID)
}

func (s *SessionService) GetSessionByID(
	ctx context.Context,
	sessionID int64,
) (models.SessionResponse, error) {
	if sessionID <= 0 {
		return models.SessionResponse{}, ErrInvalidSessionID
	}

	return s.SessionRepo.GetSessionByID(ctx, sessionID)
}

func (s *SessionService) UpdateSession(
	ctx context.Context,
	eventID int64,
	sessionID int64,
	userID string,
	userRole string,
	req models.UpdateSessionRequest,
) error {
	if eventID <= 0 || sessionID <= 0 || strings.TrimSpace(userID) == "" {
		return ErrInvalidSessionInput
	}

	if userRole != "committee" {
		return models.ErrEventStatusNotAllowed
	}

	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return ErrInvalidSessionTitle
		}
		req.Title = &trimmed
	}

	current, err := s.SessionRepo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return err
	}

	if current.EventID != eventID {
		return errors.New("session does not belong to event")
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
		return ErrInvalidSessionDuration
	}

	return s.SessionRepo.UpdateSession(
		ctx,
		eventID,
		sessionID,
		userID,
		req,
	)
}

func (s *SessionService) DeleteSession(
	ctx context.Context,
	eventID int64,
	sessionID int64,
	userID string,
	userRole string,
) error {
	if eventID <= 0 || sessionID <= 0 || strings.TrimSpace(userID) == "" {
		return ErrInvalidSessionInput
	}

	if userRole != "committee" {
		return models.ErrEventStatusNotAllowed
	}

	return s.SessionRepo.DeleteSession(
		ctx,
		eventID,
		sessionID,
		userID,
	)
}

func (s *SessionService) AddSessionSpeaker(
	ctx context.Context,
	eventID int64,
	sessionID int64,
	userID string,
	userRole string,
	req models.SessionSpeakerRequest,
) error {
	if eventID <= 0 || sessionID <= 0 || strings.TrimSpace(userID) == "" {
		return ErrInvalidSessionInput
	}

	if userRole != "committee" {
		return models.ErrEventStatusNotAllowed
	}

	if req.SpeakerID <= 0 {
		return ErrInvalidSpeakerID
	}

	if !isValidSessionSpeakerRole(req.ParticipationRole) {
		return ErrInvalidSpeakerRole
	}

	return s.SessionRepo.AddSessionSpeaker(
		ctx,
		eventID,
		sessionID,
		userID,
		req,
	)
}

func (s *SessionService) RemoveSessionSpeaker(
	ctx context.Context,
	eventID int64,
	sessionID int64,
	speakerID int64,
	userID string,
	userRole string,
) error {
	if eventID <= 0 || sessionID <= 0 || speakerID <= 0 || strings.TrimSpace(userID) == "" {
		return ErrInvalidSessionInput
	}

	if userRole != "committee" {
		return models.ErrEventStatusNotAllowed
	}

	return s.SessionRepo.RemoveSessionSpeaker(
		ctx,
		eventID,
		sessionID,
		speakerID,
		userID,
	)
}

func isValidSessionSpeakerRole(role string) bool {
	switch role {
	case "", "speaker", "moderator", "keynote_speaker", "panelist":
		return true
	default:
		return false
	}
}

func validateSessionTime(startsAt, endsAt time.Time) error {
	if !endsAt.After(startsAt) {
		return ErrInvalidSessionDuration
	}

	return nil
}
