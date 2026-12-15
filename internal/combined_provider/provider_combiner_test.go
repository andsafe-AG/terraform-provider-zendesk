package combined_provider_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"terraform-provider-zendesk/internal/combined_provider"
	"terraform-provider-zendesk/internal/provider"
)

// The mux refuses to serve when the two halves report different provider schemas.
func TestMuxAcceptsProviderSchemasOfBothHalves(t *testing.T) {
	server, err := combined_provider.BuildMuxProviderServer(provider.New("test")())
	if err != nil {
		t.Fatal(err)
	}
	resp, err := (*server).GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			t.Errorf("schema error: %s: %s", d.Summary, d.Detail)
		}
	}
	attrs := map[string]bool{}
	for _, a := range resp.Provider.Block.Attributes {
		attrs[a.Name] = a.Sensitive
	}
	for name, sensitive := range map[string]bool{"client_id": false, "client_secret": true, "scope": false} {
		gotSensitive, ok := attrs[name]
		if !ok {
			t.Errorf("provider schema misses attribute %q", name)
		} else if gotSensitive != sensitive {
			t.Errorf("attribute %q sensitive = %v, want %v", name, gotSensitive, sensitive)
		}
	}
}
