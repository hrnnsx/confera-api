package service

import (
	"context"
	"fmt"
	"strings"

	"confera/cmd/models"
	"confera/cmd/repository"
)

type RegistrationService struct {
	RegistrationRepo *repository.RegistrationRepository
}

func (s *RegistrationService) CreateRegistration(ctx context.Context, eventID int64, userID string) (models.RegistrationResponse, error) {
	if eventID <= 0 {
		return models.RegistrationResponse{}, fmt.Errorf("invalid event ID")
	}

	userID = strings.TrimSpace(userID)
	if userID == "" {
		return models.RegistrationResponse{}, fmt.Errorf("user ID is required")
	}

	return s.RegistrationRepo.CreateRegistration(ctx, eventID, userID)
}

func (s *RegistrationService) UpdateRegistrationStatus(
	ctx context.Context,
	eventID int64,
	registrationID int64,
	userID string,
	status string,
) (models.RegistrationResponse, error) {
	if eventID <= 0 {
		return models.RegistrationResponse{}, fmt.Errorf("invalid event ID")
	}

	if registrationID <= 0 {
		return models.RegistrationResponse{}, fmt.Errorf("invalid registration ID")
	}

	userID = strings.TrimSpace(userID)
	if userID == "" {
		return models.RegistrationResponse{}, fmt.Errorf("user ID is required")
	}

	status = strings.TrimSpace(strings.ToLower(status))
	if status != "accepted" && status != "rejected" {
		return models.RegistrationResponse{}, models.ErrInvalidRegistrationStatus
	}

	return s.RegistrationRepo.UpdateRegistrationStatus(
		ctx,
		eventID,
		registrationID,
		userID,
		status,
	)
}

func (s *RegistrationService) GetMyRegistrations(ctx context.Context, userID string) ([]models.RegistrationResponse, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	return s.RegistrationRepo.GetMyRegistrations(ctx, userID)
}

func (s *RegistrationService) GetRegistrationByID(ctx context.Context, registrationID int64, userID string) (models.RegistrationResponse, error) {
	if registrationID <= 0 {
		return models.RegistrationResponse{}, fmt.Errorf("invalid registration ID")
	}

	userID = strings.TrimSpace(userID)
	if userID == "" {
		return models.RegistrationResponse{}, fmt.Errorf("user ID is required")
	}

	return s.RegistrationRepo.GetRegistrationByID(ctx, registrationID, userID)
}

func (s *RegistrationService) GetEventRegistrations(ctx context.Context, eventID int64, userID string) ([]models.EventRegistrationResponse, error) {
	if eventID <= 0 {
		return nil, fmt.Errorf("invalid event ID")
	}

	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	return s.RegistrationRepo.GetEventRegistrations(ctx, eventID, userID)
}

func (s *RegistrationService) CheckIn(ctx context.Context, qrToken string, userID string) (models.CheckInResponse, error) {
	qrToken = strings.TrimSpace(qrToken)
	if qrToken == "" {
		return models.CheckInResponse{}, fmt.Errorf("QR token is required")
	}

	userID = strings.TrimSpace(userID)
	if userID == "" {
		return models.CheckInResponse{}, fmt.Errorf("user ID is required")
	}

	return s.RegistrationRepo.CheckIn(ctx, qrToken, userID)
}
