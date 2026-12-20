package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"confera/cmd/models"
)

var (
	ErrCertificateNotFound      = errors.New("certificate not found")
	ErrCertificateAlreadyExists = errors.New("certificate already exists")
	ErrCertificateNotAllowed    = errors.New("certificate is not allowed")
	ErrCertificateNotEligible   = errors.New("participant is not eligible for certificate")
)

type CertificateRepository struct {
	DB *sql.DB
}

func scanCertificate(scanner interface {
	Scan(dest ...any) error
}) (*models.CertificateResponse, error) {
	var certificate models.CertificateResponse

	err := scanner.Scan(
		&certificate.ID,
		&certificate.RegistrationID,
		&certificate.EventID,
		&certificate.EventTitle,
		&certificate.ParticipantName,
		&certificate.CertificateNumber,
		&certificate.FilePath,
		&certificate.VerificationCode,
		&certificate.IssuedAt,
	)
	if err != nil {
		return nil, err
	}

	return &certificate, nil
}

const certificateSelect = `
	SELECT
		c.id,
		c.registration_id,
		r.event_id,
		e.title,
		p.full_name,
		c.certificate_number,
		c.file_path,
		c.verification_code,
		c.issued_at
	FROM certificates c
	JOIN registrations r ON r.id = c.registration_id
	JOIN events e ON e.id = r.event_id
	JOIN profiles p ON p.id = r.user_id
`

func (r *CertificateRepository) Create(
	ctx context.Context,
	userID string,
	registrationID int64,
	certificateNumber string,
	filePath string,
	verificationCode string,
) (*models.CertificateResponse, error) {
	var eventID int64

	err := r.DB.QueryRowContext(ctx, `
		SELECT e.id
		FROM registrations rg
		JOIN events e ON e.id = rg.event_id
		JOIN attendances a ON a.registration_id = rg.id
		WHERE rg.id = $1
		  AND rg.status = 'accepted'
		  AND a.status = 'present'
		  AND e.created_by = $2
	`, registrationID, userID).Scan(&eventID)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCertificateNotEligible
	}
	if err != nil {
		return nil, err
	}

	var certificateID int64

	err = r.DB.QueryRowContext(ctx, `
		INSERT INTO certificates (
			registration_id,
			certificate_number,
			file_path,
			verification_code
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (registration_id) DO NOTHING
		RETURNING id
	`,
		registrationID,
		certificateNumber,
		filePath,
		verificationCode,
	).Scan(&certificateID)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCertificateAlreadyExists
	}
	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, certificateID)
}

func (r *CertificateRepository) GetByID(
	ctx context.Context,
	id int64,
) (*models.CertificateResponse, error) {
	certificate, err := scanCertificate(
		r.DB.QueryRowContext(
			ctx,
			certificateSelect+` WHERE c.id = $1`,
			id,
		),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCertificateNotFound
	}
	if err != nil {
		return nil, err
	}

	return certificate, nil
}

func (r *CertificateRepository) GetMyCertificates(
	ctx context.Context,
	userID string,
) ([]models.CertificateResponse, error) {
	rows, err := r.DB.QueryContext(ctx,
		certificateSelect+`
		WHERE r.user_id = $1
		ORDER BY c.issued_at DESC
		`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	certificates := make([]models.CertificateResponse, 0)

	for rows.Next() {
		certificate, err := scanCertificate(rows)
		if err != nil {
			return nil, err
		}

		certificates = append(certificates, *certificate)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return certificates, nil
}

func (r *CertificateRepository) GetMyCertificate(
	ctx context.Context,
	userID string,
	id int64,
) (*models.CertificateResponse, error) {
	certificate, err := scanCertificate(
		r.DB.QueryRowContext(
			ctx,
			certificateSelect+`
			WHERE c.id = $1
			  AND r.user_id = $2
			`,
			id,
			userID,
		),
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCertificateNotFound
	}
	if err != nil {
		return nil, err
	}

	return certificate, nil
}

func (r *CertificateRepository) Verify(
	ctx context.Context,
	code string,
) (*models.CertificateVerificationResponse, error) {
	var result models.CertificateVerificationResponse

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			c.certificate_number,
			p.full_name,
			e.title,
			c.issued_at
		FROM certificates c
		JOIN registrations r ON r.id = c.registration_id
		JOIN profiles p ON p.id = r.user_id
		JOIN events e ON e.id = r.event_id
		WHERE c.verification_code = $1
	`,
		strings.TrimSpace(code),
	).Scan(
		&result.CertificateNumber,
		&result.ParticipantName,
		&result.EventTitle,
		&result.IssuedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		result.Valid = false
		return &result, nil
	}
	if err != nil {
		return nil, err
	}

	result.Valid = true
	return &result, nil
}
