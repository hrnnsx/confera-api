package repository

import (
	"bytes"
	"confera/cmd/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type SupabaseAuthRepository struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

type supabaseRegisterPayload struct {
	Email    string         `json:"email"`
	Password string         `json:"password"`
	Data     map[string]any `json:"data"`
}

func (r *SupabaseAuthRepository) Register(ctx context.Context, req models.RegisterRequest) error {

	payload := supabaseRegisterPayload{
		Email:    req.Email,
		Password: req.Password,
		Data: map[string]any{
			"full_name":       req.FullName,
			"identity_number": req.IdentityNumber,
			"institution":     req.Institution,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("Failed to marshal register payload: %w", err)
	}

	endp := r.BaseURL + "/auth/v1/signup"

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endp, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("Failed to create register request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("apikey", r.APIKey)
	if r.Client == nil {
		return errors.New("http client is not initialized")
	}

	resp, err := r.Client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("Failed to send register request: %w", err)
	}

	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("Failed to read supabase response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Supabase registration failed: %s", string(respBody))
	}

	return nil
}
