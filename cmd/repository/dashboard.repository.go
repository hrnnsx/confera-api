package repository

import (
	"context"
	"database/sql"
	"fmt"

	"confera/cmd/models"
)

type DashboardRepository struct {
	DB *sql.DB
}

func (r *DashboardRepository) GetCommitteeStatistics(
	ctx context.Context,
	userID string,
) (models.CommitteeDashboardStatistics, error) {
	var statistics models.CommitteeDashboardStatistics

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			COUNT(DISTINCT e.id),
			COUNT(DISTINCT rg.id),
			COUNT(DISTINCT a.id) FILTER (
				WHERE a.status = 'present'
			)
		FROM events e
		LEFT JOIN registrations rg
			ON rg.event_id = e.id
		LEFT JOIN attendances a
			ON a.registration_id = rg.id
		WHERE e.created_by = $1
	`, userID).Scan(
		&statistics.TotalEvents,
		&statistics.TotalRegistrations,
		&statistics.TotalAttendance,
	)

	if err != nil {
		return statistics, fmt.Errorf("get committee dashboard statistics: %w", err)
	}

	return statistics, nil
}
