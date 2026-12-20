package models

import "time"

type CertificateResponse struct {
	ID                int64     `json:"id"`
	RegistrationID    int64     `json:"registration_id"`
	EventID           int64     `json:"event_id"`
	EventTitle        string    `json:"event_title"`
	ParticipantName   string    `json:"participant_name"`
	CertificateNumber string    `json:"certificate_number"`
	FilePath          string    `json:"file_path,omitempty"`
	VerificationCode  string    `json:"verification_code"`
	IssuedAt          time.Time `json:"issued_at"`
}

type CertificateVerificationResponse struct {
	Valid             bool      `json:"valid"`
	CertificateNumber string    `json:"certificate_number,omitempty"`
	ParticipantName   string    `json:"participant_name,omitempty"`
	EventTitle        string    `json:"event_title,omitempty"`
	IssuedAt          time.Time `json:"issued_at,omitempty"`
}
