package service

import (
	"context"
	"fmt"
	"strings"

	"confera/cmd/models"
	"confera/cmd/repository"
)

type DashboardService struct {
	DashboardRepo *repository.DashboardRepository
}

func (s *DashboardService) GetCommitteeStatistics(
	ctx context.Context,
	userID string,
) (models.CommitteeDashboardStatistics, error) {
	userID = strings.TrimSpace(userID)

	if userID == "" {
		return models.CommitteeDashboardStatistics{}, fmt.Errorf("user ID is required")
	}

	return s.DashboardRepo.GetCommitteeStatistics(ctx, userID)
}
