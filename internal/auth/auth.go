// Package auth holds what both halves of the muxed provider share for authenticating against Zendesk:
// the descriptions of the auth attributes (the mux requires identical provider schemas), the base URL
// and the OAuth client credentials token request.
package auth

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	DescriptionClientID     = "Identifier of a confidential Zendesk OAuth client. Use together with `client_secret` instead of `email` and `token`."
	DescriptionClientSecret = "Secret of the Zendesk OAuth client given in `client_id`."
	DescriptionScope        = "Space-separated scopes to request with the client credentials grant. Must be allowed by the OAuth client. Defaults to `read write`."

	DefaultScope = "read write"
)

// BaseURL returns the Zendesk host for an account. An account containing "localhost" points at a local mock
// server, on port 8080 or on the port following "localhostPort".
func BaseURL(account string) string {
	if strings.Contains(account, "localhost") {
		if strings.Contains(account, "Port") {
			return "http://localhost:" + strings.Replace(account, "localhostPort", "", 1)
		}
		return "http://localhost:8080"
	}
	return fmt.Sprintf("https://%s.zendesk.com", account)
}

// Authorization returns the value of the Authorization header: a bearer token from the client credentials grant
// when clientID is set, otherwise Basic auth with email and API token.
func Authorization(ctx context.Context, baseURL, email, apiToken, clientID, clientSecret, scope string) (string, error) {
	if clientID == "" {
		return "Basic " + base64.StdEncoding.EncodeToString([]byte(email+"/token:"+apiToken)), nil
	}
	token, err := AccessToken(ctx, http.DefaultClient, baseURL, clientID, clientSecret, scope)
	if err != nil {
		return "", err
	}
	return "Bearer " + token, nil
}

// AccessToken requests an access token with the client credentials grant.
// https://developer.zendesk.com/api-reference/ticketing/oauth/grant_type_tokens/
func AccessToken(ctx context.Context, httpClient *http.Client, baseURL, clientID, clientSecret, scope string) (string, error) {
	if scope == "" {
		scope = DefaultScope
	}
	body, err := json.Marshal(map[string]string{
		"grant_type":    "client_credentials",
		"client_id":     clientID,
		"client_secret": clientSecret,
		"scope":         scope,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/oauth/tokens", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("requesting Zendesk OAuth token: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading Zendesk OAuth token response: %w", err)
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("zendesk OAuth token request failed with status %d: %s", resp.StatusCode, respBody)
	}

	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(respBody, &token); err != nil {
		return "", fmt.Errorf("parsing Zendesk OAuth token response: %w", err)
	}
	if token.AccessToken == "" {
		return "", fmt.Errorf("zendesk OAuth token response contains no access_token")
	}
	return token.AccessToken, nil
}
