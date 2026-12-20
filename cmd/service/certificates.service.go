package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"confera/cmd/models"
	"confera/cmd/repository"
)

type CertificateService struct {
	CertificateRepo *repository.CertificateRepository
	StorageRepo     *repository.StorageRepository
}

func generateCertificateCode(prefix string, randomBytes int) (string, error) {
	buffer := make([]byte, randomBytes)

	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}

	return prefix + strings.ToUpper(hex.EncodeToString(buffer)), nil
}

func (s *CertificateService) Issue(
	ctx context.Context,
	userID string,
	registrationID int64,
	file io.Reader,
	filename string,
	contentType string,
) (*models.CertificateResponse, error) {
	if strings.TrimSpace(userID) == "" ||
		registrationID <= 0 ||
		file == nil {
		return nil, errors.New("invalid certificate request")
	}

	if !strings.EqualFold(filepath.Ext(filename), ".pdf") {
		return nil, errors.New("certificate file must be PDF")
	}

	if contentType != "application/pdf" &&
		contentType != "application/octet-stream" {
		return nil, errors.New("invalid certificate content type")
	}

	certificateNumber, err := generateCertificateCode("CNF-", 8)
	if err != nil {
		return nil, err
	}

	verificationCode, err := generateCertificateCode("CNF-VERIFY-", 16)
	if err != nil {
		return nil, err
	}

	filePath := fmt.Sprintf(
		"certificates/%s/%d/%s.pdf",
		time.Now().Format("2006/01"),
		registrationID,
		certificateNumber,
	)

	if err := s.StorageRepo.Upload(
		ctx,
		filePath,
		file,
		"application/pdf",
	); err != nil {
		return nil, err
	}

	certificate, err := s.CertificateRepo.Create(
		ctx,
		userID,
		registrationID,
		certificateNumber,
		filePath,
		verificationCode,
	)

	if err != nil {
		// Remove the uploaded object if metadata insertion fails.
		_ = s.StorageRepo.Delete(ctx, filePath)
		return nil, err
	}

	return certificate, nil
}

func (s *CertificateService) GetMyCertificates(
	ctx context.Context,
	userID string,
) ([]models.CertificateResponse, error) {
	return s.CertificateRepo.GetMyCertificates(ctx, userID)
}

func (s *CertificateService) GetMyCertificateDownloadURL(
	ctx context.Context,
	userID string,
	certificateID int64,
) (string, *models.CertificateResponse, error) {
	certificate, err := s.CertificateRepo.GetMyCertificate(
		ctx,
		userID,
		certificateID,
	)
	if err != nil {
		return "", nil, err
	}

	downloadURL, err := s.StorageRepo.CreateSignedURL(
		ctx,
		certificate.FilePath,
		600,
	)
	if err != nil {
		return "", nil, err
	}

	return downloadURL, certificate, nil
}

func (s *CertificateService) Verify(
	ctx context.Context,
	code string,
) (*models.CertificateVerificationResponse, error) {
	if strings.TrimSpace(code) == "" {
		return nil, errors.New("verification code is required")
	}

	return s.CertificateRepo.Verify(ctx, code)
}
