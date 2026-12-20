package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strings"

	"confera/cmd/models"
	"confera/cmd/repository"
)

var (
	ErrInvalidDocument  = errors.New("invalid document")
	ErrDocumentTooLarge = errors.New("document exceeds maximum size")
)

const (
	maxDocumentSize = 20 << 20
	signedURLExpiry = 600
)

type EventDocumentService struct {
	DocumentRepo *repository.EventDocumentRepository
	StorageRepo  *repository.StorageRepository
}

func (s *EventDocumentService) Upload(
	ctx context.Context,
	eventID int64,
	userID string,
	title string,
	description *string,
	fileName string,
	contentType string,
	fileSize int64,
	file io.Reader,
) (*models.EventDocumentResponse, error) {
	if eventID <= 0 || userID == "" {
		return nil, ErrInvalidDocument
	}

	title = strings.TrimSpace(title)
	if title == "" {
		return nil, ErrInvalidDocument
	}

	if fileSize <= 0 {
		return nil, ErrInvalidDocument
	}

	if fileSize > maxDocumentSize {
		return nil, ErrDocumentTooLarge
	}

	fileName = filepath.Base(fileName)
	extension := strings.ToLower(filepath.Ext(fileName))

	allowedExtensions := map[string]bool{
		".pdf":  true,
		".doc":  true,
		".docx": true,
		".ppt":  true,
		".pptx": true,
		".xls":  true,
		".xlsx": true,
		".txt":  true,
		".png":  true,
		".jpg":  true,
		".jpeg": true,
	}

	if !allowedExtensions[extension] {
		return nil, ErrInvalidDocument
	}

	if contentType == "" || contentType == "application/octet-stream" {
		contentType = mime.TypeByExtension(extension)
	}

	if contentType == "" {
		return nil, ErrInvalidDocument
	}

	if description != nil {
		value := strings.TrimSpace(*description)
		if value == "" {
			description = nil
		} else {
			description = &value
		}
	}

	_, err := s.DocumentRepo.GetByEventID(
		ctx,
		eventID,
		userID,
		"committee",
	)
	if err != nil {
		return nil, err
	}

	randomID, err := generateDocumentID()
	if err != nil {
		return nil, err
	}

	storagePath := fmt.Sprintf(
		"events/%d/%s%s",
		eventID,
		randomID,
		extension,
	)

	if err := s.StorageRepo.Upload(
		ctx,
		storagePath,
		file,
		contentType,
	); err != nil {
		return nil, err
	}

	document, err := s.DocumentRepo.Create(
		ctx,
		eventID,
		userID,
		title,
		description,
		storagePath,
	)

	if err != nil {
		_ = s.StorageRepo.Delete(ctx, storagePath)
		return nil, err
	}

	return document, nil
}

func (s *EventDocumentService) GetByEventID(
	ctx context.Context,
	eventID int64,
	userID string,
	userRole string,
) ([]models.EventDocumentResponse, error) {
	if eventID <= 0 || userID == "" {
		return nil, ErrInvalidDocument
	}

	return s.DocumentRepo.GetByEventID(
		ctx,
		eventID,
		userID,
		userRole,
	)
}

func (s *EventDocumentService) GetDownloadURL(
	ctx context.Context,
	documentID int64,
	userID string,
	userRole string,
) (*models.EventDocumentDownloadResponse, error) {
	if documentID <= 0 || userID == "" {
		return nil, ErrInvalidDocument
	}

	document, err := s.DocumentRepo.GetAccessibleDocument(
		ctx,
		documentID,
		userID,
		userRole,
	)
	if err != nil {
		return nil, err
	}

	signedURL, err := s.StorageRepo.CreateSignedURL(
		ctx,
		document.FilePath,
		signedURLExpiry,
	)
	if err != nil {
		return nil, err
	}

	return &models.EventDocumentDownloadResponse{
		ID:          document.ID,
		Title:       document.Title,
		DownloadURL: signedURL,
	}, nil
}

func (s *EventDocumentService) Delete(
	ctx context.Context,
	documentID int64,
	userID string,
) error {
	if documentID <= 0 || userID == "" {
		return ErrInvalidDocument
	}

	// Check ownership before touching storage.
	document, err := s.DocumentRepo.GetAccessibleDocument(
		ctx,
		documentID,
		userID,
		"committee",
	)
	if err != nil {
		return err
	}

	if err := s.StorageRepo.Delete(ctx, document.FilePath); err != nil {
		return err
	}

	_, err = s.DocumentRepo.Delete(ctx, documentID, userID)
	return err
}

func generateDocumentID() (string, error) {
	id, err := randomBytes(16)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", id), nil
}

func randomBytes(length int) ([]byte, error) {
	value := make([]byte, length)

	if _, err := rand.Read(value); err != nil {
		return nil, err
	}

	return value, nil
}
