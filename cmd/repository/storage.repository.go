package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

type StorageRepository struct {
	BaseURL string
	APIKey  string
	Bucket  string
	Client  *http.Client
}

func NewStorageRepository(baseURL, apiKey, bucket string) *StorageRepository {
	return &StorageRepository{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Bucket:  bucket,
		Client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (r *StorageRepository) validate() error {
	if r.BaseURL == "" || r.APIKey == "" || r.Bucket == "" {
		return errors.New("storage configuration is incomplete")
	}

	if r.Client == nil {
		return errors.New("storage HTTP client is not configured")
	}

	return nil
}

func (r *StorageRepository) objectURL(path string) string {
	return r.BaseURL +
		"/storage/v1/object/" +
		url.PathEscape(r.Bucket) +
		"/" +
		escapeObjectPath(path)
}

func escapeObjectPath(path string) string {
	parts := strings.Split(path, "/")

	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}

	return strings.Join(parts, "/")
}

func (r *StorageRepository) newRequest(
	ctx context.Context,
	method string,
	endpoint string,
	body io.Reader,
	contentType string,
) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", r.APIKey)
	req.Header.Set("Authorization", "Bearer "+r.APIKey)

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return req, nil
}

func (r *StorageRepository) Upload(ctx context.Context, path string, file io.Reader, contentType string) error {
	if err := r.validate(); err != nil {
		return err
	}

	req, err := r.newRequest(
		ctx,
		http.MethodPost,
		r.objectURL(path),
		file,
		contentType,
	)
	if err != nil {
		return err
	}

	req.Header.Set("x-upsert", "false")

	resp, err := r.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf(
			"storage upload failed: status %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	return nil
}

func (r *StorageRepository) Delete(
	ctx context.Context,
	path string,
) error {
	if err := r.validate(); err != nil {
		return err
	}

	payload := map[string][]string{
		"prefixes": {path},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := r.BaseURL +
		"/storage/v1/object/" +
		url.PathEscape(r.Bucket)

	req, err := r.newRequest(
		ctx,
		http.MethodDelete,
		endpoint,
		bytes.NewReader(body),
		"application/json",
	)
	if err != nil {
		return err
	}

	resp, err := r.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf(
			"storage delete failed: status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	return nil
}

func (r *StorageRepository) CreateSignedURL(ctx context.Context, path string, expiresIn int) (string, error) {
	if err := r.validate(); err != nil {
		return "", err
	}

	payload := map[string]int{
		"expiresIn": expiresIn,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := strings.TrimRight(r.BaseURL, "/") +
		"/storage/v1/object/sign/" +
		url.PathEscape(r.Bucket) +
		"/" +
		escapeObjectPath(path)

	req, err := r.newRequest(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewReader(body),
		"application/json",
	)
	if err != nil {
		return "", err
	}

	resp, err := r.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf(
			"signed URL creation failed: status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	var result struct {
		SignedURL string `json:"signedURL"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.SignedURL == "" {
		return "", errors.New("storage returned an empty signed URL")
	}

	var signedURL string

	if strings.HasPrefix(result.SignedURL, "http://") ||
		strings.HasPrefix(result.SignedURL, "https://") {
		signedURL = result.SignedURL
	} else {
		baseURL := strings.TrimRight(r.BaseURL, "/")

		switch {
		case strings.HasPrefix(result.SignedURL, "/storage/v1/"):
			signedURL = baseURL + result.SignedURL
		case strings.HasPrefix(result.SignedURL, "/"):
			signedURL = baseURL + "/storage/v1" + result.SignedURL
		default:
			signedURL = baseURL + "/storage/v1/" + result.SignedURL
		}
	}

	parsedURL, err := url.Parse(signedURL)
	if err != nil {
		return "", err
	}

	query := parsedURL.Query()
	query.Set("download", filepath.Base(path))
	parsedURL.RawQuery = query.Encode()

	return parsedURL.String(), nil
}
