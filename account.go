package anyapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type profileResponse struct {
	ID                 string  `json:"id"`
	Email              *string `json:"email"`
	Status             string  `json:"status"`
	CreatedAt          string  `json:"createdAt"`
	OnboardingComplete bool    `json:"onboardingComplete"`
}

func mapProfile(raw profileResponse) AccountProfile {
	profile := AccountProfile{
		ID:                 raw.ID,
		Status:             raw.Status,
		CreatedAt:          raw.CreatedAt,
		OnboardingComplete: raw.OnboardingComplete,
	}
	if raw.Email != nil {
		profile.Email = *raw.Email
	}
	return profile
}

// AgentSignup bootstraps a trial API key without an existing account by calling
// POST /agent/signup with no auth header. Options.HTTPClient defaults to a new
// http.Client; Options.BaseURL defaults to DefaultBaseURL.
func AgentSignup(ctx context.Context, options AgentSignupOptions) (*AgentSignupResult, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(options.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	bodyMap := map[string]string{}
	if options.SponsorEmail != "" {
		bodyMap["sponsorEmail"] = options.SponsorEmail
	}
	if options.Label != "" {
		bodyMap["label"] = options.Label
	}
	body, err := json.Marshal(bodyMap)
	if err != nil {
		return nil, &AnyAPIError{Message: "marshal signup body: " + err.Error(), Status: 0}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/agent/signup", bytes.NewReader(body))
	if err != nil {
		return nil, &AnyAPIError{Message: "build signup request: " + err.Error(), Status: 0}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", defaultUserAgent)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, &ConnectionError{AnyAPIError: AnyAPIError{Message: err.Error(), Status: 0}}
	}
	defer resp.Body.Close()
	data, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, &ConnectionError{AnyAPIError: AnyAPIError{Message: readErr.Error(), Status: 0}}
	}
	requestID := requestIDFromHeader(resp.Header)
	if resp.StatusCode != http.StatusOK {
		message, code := messageFromBody(data, resp.StatusCode)
		return nil, errorFromStatus(resp.StatusCode, message, requestID, code, 0, false)
	}
	var parsed AgentSignupResult
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, &AnyAPIError{Message: "failed to parse response JSON", Status: 200, RequestID: requestID}
	}
	return &parsed, nil
}
