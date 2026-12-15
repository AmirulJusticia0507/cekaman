package captcha

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	ErrNotConfigured = errors.New("reCAPTCHA is not configured")
	ErrRejected      = errors.New("reCAPTCHA response was rejected")
	ErrUnavailable   = errors.New("reCAPTCHA verification is unavailable")
)

const verifyURL = "https://www.google.com/recaptcha/api/siteverify"

type GoogleVerifier struct {
	secret           string
	expectedHostname string
	endpoint         string
	client           *http.Client
}

type verifyResponse struct {
	Success  bool     `json:"success"`
	Hostname string   `json:"hostname"`
	Errors   []string `json:"error-codes"`
}

func NewGoogleVerifier(secret, frontendURL string) *GoogleVerifier {
	hostname := ""
	if parsed, err := url.Parse(strings.TrimSpace(frontendURL)); err == nil {
		hostname = strings.ToLower(parsed.Hostname())
	}
	return &GoogleVerifier{
		secret:           strings.TrimSpace(secret),
		expectedHostname: hostname,
		endpoint:         verifyURL,
		client:           &http.Client{Timeout: 5 * time.Second},
	}
}

func (v *GoogleVerifier) Verify(ctx context.Context, token string) error {
	if v == nil || v.secret == "" {
		return ErrNotConfigured
	}
	token = strings.TrimSpace(token)
	if token == "" || len(token) > 4096 {
		return ErrRejected
	}

	form := url.Values{
		"secret":   {v.secret},
		"response": {token},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("create reCAPTCHA request: %w", ErrUnavailable)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("send reCAPTCHA request: %w", ErrUnavailable)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return ErrUnavailable
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, (32<<10)+1))
	if err != nil || len(body) > 32<<10 {
		return ErrUnavailable
	}
	var result verifyResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("decode reCAPTCHA response: %w", ErrUnavailable)
	}
	if !result.Success {
		return ErrRejected
	}
	if v.expectedHostname != "" && !strings.EqualFold(strings.TrimSpace(result.Hostname), v.expectedHostname) {
		return ErrRejected
	}
	return nil
}
