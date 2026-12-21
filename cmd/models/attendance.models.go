package models

import "time"

type UpdateAttendanceRequest struct {
	Status string `json:"status" binding:"required"`
}

type AttendanceResponse struct {
	AttendanceID      *int64     `json:"attendance_id"`
	RegistrationID    int64      `json:"registration_id"`
	EventID           int64      `json:"event_id"`
	EventTitle        string     `json:"event_title"`
	ParticipantName   string     `json:"participant_name"`
	IdentityNumber    *string    `json:"identity_number,omitempty"`
	Institution       *string    `json:"institution,omitempty"`
	RegistrationCode  string     `json:"registration_code"`
	Status            string     `json:"status"`
	CheckedInAt       *time.Time `json:"checked_in_at"`
	CertificateIssued bool       `json:"certificate_issued"`
}
