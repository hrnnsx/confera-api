package models

type CommitteeDashboardStatistics struct {
	TotalEvents        int64 `json:"total_events"`
	TotalRegistrations int64 `json:"total_registrations"`
	TotalAttendance    int64 `json:"total_attendance"`
}
