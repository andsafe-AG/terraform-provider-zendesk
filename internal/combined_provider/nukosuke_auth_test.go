package combined_provider

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	client "github.com/nukosuke/go-zendesk/zendesk"
)

func TestConfigureNukosukeUsesBearerTokenWithClientID(t *testing.T) {
	apiAuth := configureAndCallTicketFields(t, map[string]interface{}{
		"client_id":     "zendesk_config",
		"client_secret": "s3cret",
	})
	if apiAuth != "Bearer tok123" {
		t.Errorf("Authorization = %q, want %q", apiAuth, "Bearer tok123")
	}
}

func TestConfigureNukosukeKeepsAPITokenWithoutClientID(t *testing.T) {
	apiAuth := configureAndCallTicketFields(t, map[string]interface{}{
		"email": "a@b.de",
		"token": "apitoken",
	})
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("a@b.de/token:apitoken"))
	if apiAuth != want {
		t.Errorf("Authorization = %q, want %q", apiAuth, want)
	}
}

// configureAndCallTicketFields configures the nukosuke half against a fake Zendesk, lists the ticket fields
// and returns the Authorization header of that API request.
func configureAndCallTicketFields(t *testing.T, config map[string]interface{}) string {
	var apiAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/oauth/tokens" {
			_, _ = w.Write([]byte(`{"access_token":"tok123"}`))
			return
		}
		apiAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"ticket_fields":[]}`))
	}))
	defer server.Close()

	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	config["account"] = "localhostPort" + u.Port()

	p := nukosukeProvider()
	meta, diags := configureNukosuke(context.Background(), schema.TestResourceDataRaw(t, p.Schema, config))
	if diags.HasError() {
		t.Fatalf("configure failed: %v", diags)
	}
	if _, _, err := meta.(*client.Client).GetTicketFields(context.Background()); err != nil {
		t.Fatal(err)
	}
	return apiAuth
}
