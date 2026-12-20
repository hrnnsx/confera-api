package service

import (
	"context"
	"fmt"
	"strings"

	"confera/cmd/models"
	"confera/cmd/repository"
)

type AttendanceService struct {
	AttendanceRepo *repository.AttendanceRepository
}

func (s *AttendanceService) GetMyAttendance(ctx context.Context, userID string) ([]models.AttendanceResponse, error) {
	userID = strings.TrimSpace(userID)

	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	return s.AttendanceRepo.GetMyAttendance(ctx, userID)
}

func (s *AttendanceService) GetEventAttendance(ctx context.Context, eventID int64, userID string) ([]models.AttendanceResponse, error) {
	if eventID <= 0 {
		return nil, fmt.Errorf("invalid event ID")
	}

	userID = strings.TrimSpace(userID)

	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	return s.AttendanceRepo.GetEventAttendance(ctx, eventID, userID)
}

func (s *AttendanceService) UpdateAttendance(ctx context.Context, registrationID int64, userID string, status string) (models.AttendanceResponse, error) {
	if registrationID <= 0 {
		return models.AttendanceResponse{}, fmt.Errorf("invalid registration ID")
	}

	userID = strings.TrimSpace(userID)

	if userID == "" {
		return models.AttendanceResponse{}, fmt.Errorf("user ID is required")
	}

	status = strings.ToLower(strings.TrimSpace(status))

	switch status {
	case "present", "absent", "excused":
	default:
		return models.AttendanceResponse{}, fmt.Errorf("invalid attendance status")
	}

	return s.AttendanceRepo.UpdateAttendance(
		ctx,
		registrationID,
		userID,
		status,
	)
}
