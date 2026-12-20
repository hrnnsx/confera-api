package models

import "time"

type EventDocumentResponse struct {
	ID          int64     `json:"id"`
	EventID     int64     `json:"event_id"`
	UploadedBy  string    `json:"uploaded_by"`
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	FilePath    string    `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
}

type EventDocumentDownloadResponse struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	DownloadURL string `json:"download_url"`
}
