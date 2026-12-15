package combined_provider

import (
	"context"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	client "github.com/nukosuke/go-zendesk/zendesk"
	"github.com/nukosuke/terraform-provider-zendesk/zendesk"

	"terraform-provider-zendesk/internal/auth"
)

// nukosukeProvider returns the embedded nukosuke provider with the OAuth attributes of the andsafe provider,
// so that both halves of the mux have the same provider schema.
func nukosukeProvider() *schema.Provider {
	p := zendesk.Provider()
	p.Schema["client_id"] = &schema.Schema{
		Type:        schema.TypeString,
		Optional:    true,
		Description: auth.DescriptionClientID,
	}
	p.Schema["client_secret"] = &schema.Schema{
		Type:        schema.TypeString,
		Optional:    true,
		Sensitive:   true,
		Description: auth.DescriptionClientSecret,
	}
	p.Schema["scope"] = &schema.Schema{
		Type:        schema.TypeString,
		Optional:    true,
		Description: auth.DescriptionScope,
	}
	p.ConfigureContextFunc = configureNukosuke
	return p
}

// configureNukosuke replaces the configure function of the nukosuke provider, which only supports API tokens.
// The andsafe half validates the auth attributes, so this function does not repeat those checks.
func configureNukosuke(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
	account := d.Get("account").(string)

	zd, err := client.NewClient(nil)
	if err != nil {
		return nil, diag.FromErr(err)
	}
	if strings.Contains(account, "localhost") {
		err = zd.SetEndpointURL(auth.BaseURL(account) + "/api/v2")
	} else {
		err = zd.SetSubdomain(account)
	}
	if err != nil {
		return nil, diag.FromErr(err)
	}

	clientID := d.Get("client_id").(string)
	if clientID == "" {
		zd.SetCredential(client.NewAPITokenCredential(d.Get("email").(string), d.Get("token").(string)))
		return zd, nil
	}

	// shortcut: each half of the mux requests its own token, two token requests per run. Share one token if
	// Zendesk rate limits the token endpoint.
	token, err := auth.AccessToken(ctx, http.DefaultClient, auth.BaseURL(account), clientID,
		d.Get("client_secret").(string), d.Get("scope").(string))
	if err != nil {
		return nil, diag.FromErr(err)
	}
	zd.SetCredential(client.NewBearerTokenCredential(token))
	return zd, nil
}
