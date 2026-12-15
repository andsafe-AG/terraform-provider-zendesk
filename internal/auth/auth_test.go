package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccessTokenSendsClientCredentialsGrant(t *testing.T) {
	var got map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/oauth/tokens" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok123","token_type":"bearer","expires_in":1800}`))
	}))
	defer server.Close()

	token, err := AccessToken(context.Background(), server.Client(), server.URL, "my_client", "s3cret", "")
	if err != nil {
		t.Fatal(err)
	}
	if token != "tok123" {
		t.Errorf("token = %q, want tok123", token)
	}
	want := map[string]string{
		"grant_type":    "client_credentials",
		"client_id":     "my_client",
		"client_secret": "s3cret",
		"scope":         DefaultScope,
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("request body %s = %q, want %q", k, got[k], v)
		}
	}
}

func TestAccessTokenReturnsZendeskError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_scope"}`))
	}))
	defer server.Close()

	_, err := AccessToken(context.Background(), server.Client(), server.URL, "my_client", "s3cret", "tickets:read")
	if err == nil || !strings.Contains(err.Error(), "invalid_scope") || !strings.Contains(err.Error(), "400") {
		t.Errorf("err = %v, want status 400 and the Zendesk error", err)
	}
}

func TestAuthorizationWithoutClientIDUsesAPIToken(t *testing.T) {
	header, err := Authorization(context.Background(), "http://unused", "a@b.de", "apitoken", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("a@b.de/token:apitoken"))
	if header != want {
		t.Errorf("header = %q, want %q", header, want)
	}
}

func TestBaseURL(t *testing.T) {
	cases := map[string]string{
		"andsafe1129":       "https://andsafe1129.zendesk.com",
		"localhost":         "http://localhost:8080",
		"localhostPort4010": "http://localhost:4010",
	}
	for account, want := range cases {
		if got := BaseURL(account); got != want {
			t.Errorf("BaseURL(%q) = %q, want %q", account, got, want)
		}
	}
}
