package threat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Result struct {
	Status      string     `json:"status"`
	Provider    string     `json:"provider,omitempty"`
	ThreatTypes []string   `json:"threatTypes"`
	CheckedAt   *time.Time `json:"checkedAt"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
}

type Checker interface {
	Check(context.Context, string) Result
}

type WebRiskChecker struct {
	apiKey   string
	client   *http.Client
	endpoint string
}

func NewWebRiskChecker(apiKey string) *WebRiskChecker {
	return &WebRiskChecker{
		apiKey:   strings.TrimSpace(apiKey),
		client:   &http.Client{Timeout: 2 * time.Second},
		endpoint: "https://webrisk.googleapis.com/v1/uris:search",
	}
}

type webRiskResponse struct {
	Threat *struct {
		ThreatTypes []string `json:"threatTypes"`
		ExpireTime  string   `json:"expireTime"`
	} `json:"threat"`
}

// Check sends only the normalized hostname, without URL path or query, to reduce shared user data.
func (c *WebRiskChecker) Check(ctx context.Context, hostname string) Result {
	if c.apiKey == "" {
		return Result{Status: "NOT_CONFIGURED", ThreatTypes: []string{}}
	}

	params := url.Values{}
	params.Set("key", c.apiKey)
	params.Set("uri", "https://"+hostname+"/")
	params.Add("threatTypes", "SOCIAL_ENGINEERING")
	params.Add("threatTypes", "MALWARE")
	params.Add("threatTypes", "UNWANTED_SOFTWARE")
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return unavailable()
	}
	response, err := c.client.Do(request)
	if err != nil {
		return unavailable()
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return unavailable()
	}

	var payload webRiskResponse
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return unavailable()
	}
	now := time.Now().UTC()
	result := Result{Status: "NO_KNOWN_THREAT", Provider: "Google Web Risk", ThreatTypes: []string{}, CheckedAt: &now}
	if payload.Threat != nil {
		result.Status = "KNOWN_THREAT"
		result.ThreatTypes = payload.Threat.ThreatTypes
		if payload.Threat.ExpireTime != "" {
			if expiry, err := time.Parse(time.RFC3339Nano, payload.Threat.ExpireTime); err == nil {
				expiry = expiry.UTC()
				result.ExpiresAt = &expiry
			}
		}
	}
	return result
}

func unavailable() Result {
	return Result{Status: "UNAVAILABLE", Provider: "Google Web Risk", ThreatTypes: []string{}}
}
