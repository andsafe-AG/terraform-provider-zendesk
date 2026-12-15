// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"terraform-provider-zendesk/internal/auth"
	"terraform-provider-zendesk/zendesk_api"
	"terraform-provider-zendesk/zendesk_webhook_api"
)

// Ensure zendeskProvider satisfies various provider interfaces.
var _ provider.Provider = &zendeskProvider{}

// zendeskProvider defines the provider implementation.
type zendeskProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

type zendeskProviderData struct {
	supportApi *zendesk_api.SupportApi
	webhookApi *zendesk_webhook_api.WebhookApi
}

// zendeskProviderModel maps provider schema data to a Go type.
type zendeskProviderModel struct {
	Account      types.String `tfsdk:"account"`
	Email        types.String `tfsdk:"email"`
	Token        types.String `tfsdk:"token"`
	ClientID     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`
	Scope        types.String `tfsdk:"scope"`
}

func (p *zendeskProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "zendesk"
	resp.Version = p.version
}

// Schema defines the provider-level schema for configuration data.
func (p *zendeskProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "",
		Attributes: map[string]schema.Attribute{
			"account": schema.StringAttribute{
				Description: "Account name of your Zendesk instance.",
				Optional:    true,
			},
			"email": schema.StringAttribute{
				Description: "Email address of agent user who have permission to access the API.",
				Optional:    true,
			},
			"token": schema.StringAttribute{
				Description: "[API token](https://developer.zendesk.com/rest_api/docs/support/introduction#api-token) for your Zendesk instance.",
				Optional:    true,
				Sensitive:   true,
			},
			"client_id": schema.StringAttribute{
				Description: auth.DescriptionClientID,
				Optional:    true,
			},
			"client_secret": schema.StringAttribute{
				Description: auth.DescriptionClientSecret,
				Optional:    true,
				Sensitive:   true,
			},
			"scope": schema.StringAttribute{
				Description: auth.DescriptionScope,
				Optional:    true,
			},
		},
	}
}

func (p *zendeskProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Retrieve provider data from configuration
	tflog.Info(ctx, "Configuring Zendesk Provider")

	var config zendeskProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// If practitioner provided a configuration value for any of the
	// attributes, it must be a known value.

	if config.Account.IsUnknown() {
		errorSummary := "Unknown Zendesk API Account"
		tflog.Error(ctx, errorSummary)
		resp.Diagnostics.AddAttributeError(
			path.Root("account"),
			errorSummary,
			"The provider cannot create the Zendesk API client as there is an unknown configuration value for the Zendesk API account URL. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the ZENDESK_ACCOUNT environment variable.",
		)
	}

	if config.Email.IsUnknown() {
		errorSummary := "Unknown Zendesk API Email"
		tflog.Error(ctx, errorSummary)
		resp.Diagnostics.AddAttributeError(
			path.Root("email"),
			errorSummary,
			"The provider cannot create the Zendesk API client as there is an unknown configuration value for the Zendesk API Email Address. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the ZENDESK_EMAIL environment variable.",
		)
	}

	if config.Token.IsUnknown() {
		errorSummary := "Unknown Zendesk API Token"
		tflog.Error(ctx, errorSummary)
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			errorSummary,
			"The provider cannot create the Zendesk API client as there is an unknown configuration value for the Zendesk API Token. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the ZENDESK_TOKEN environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	var hostUrl, email, apiToken string
	clientID := config.ClientID.ValueString()
	clientSecret := config.ClientSecret.ValueString()
	useOAuth := clientID != "" || clientSecret != ""

	if !config.Account.IsNull() {
		hostUrl = auth.BaseURL(config.Account.ValueString())
		tflog.Debug(ctx, "Used account from configuration")
	}

	if !config.Email.IsNull() {
		email = config.Email.ValueString()
		tflog.Debug(ctx, "Used email from configuration")
	}

	if !config.Token.IsNull() {
		apiToken = config.Token.ValueString()
		tflog.Debug(ctx, "Used token from configuration")
	}

	// If any of the expected configurations are missing, return
	// errors with provider-specific guidance.

	if hostUrl == "" {
		tflog.Error(ctx, "Missing Zendesk API Account")
		resp.Diagnostics.AddAttributeError(
			path.Root("account"),
			"Missing Zendesk API Account",
			"The provider cannot create the Zendesk API client as there is a missing or empty value for the Zendesk API account. "+
				"Set the account value in the configuration or use the ZENDESK_ACCOUNT environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if useOAuth && (email != "" || apiToken != "") {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_id"),
			"Conflicting Zendesk Authentication",
			"Set either client_id and client_secret (OAuth) or email and token (API token), not both.",
		)
	}

	if useOAuth && clientID == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_id"),
			"Missing Zendesk OAuth Client ID",
			"client_secret is set, so client_id must be set as well.",
		)
	}

	if useOAuth && clientSecret == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_secret"),
			"Missing Zendesk OAuth Client Secret",
			"client_id is set, so client_secret must be set as well.",
		)
	}

	if !useOAuth && email == "" {
		tflog.Error(ctx, "Missing Zendesk API Email")
		resp.Diagnostics.AddAttributeError(
			path.Root("email"),
			"Missing Zendesk API Email",
			"The provider cannot create the Zendesk API client as there is a missing or empty value for the Zendesk API email. "+
				"Set the email value in the configuration or use the ZENDESK_EMAIL environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if !useOAuth && apiToken == "" {
		tflog.Error(ctx, "Missing Zendesk API Token")
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Missing Zendesk API Token",
			"The provider cannot create the Zendesk API client as there is a missing or empty value for the Zendesk API token. "+
				"Set the token value in the configuration or use the ZENDESK_TOKEN environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	authorization, err := auth.Authorization(ctx, hostUrl, email, apiToken, clientID, clientSecret, config.Scope.ValueString())
	if err != nil {
		tflog.Error(ctx, "Zendesk Authentication Failed")
		resp.Diagnostics.AddError("Zendesk Authentication Failed", err.Error())
		return
	}

	tflog.Debug(ctx, "Creating Zendesk API clients")
	// Make the Zendesk clients available during DataSource and Resource
	// type Configure methods.*/
	providerData := zendeskProviderData{
		supportApi: zendesk_api.NewSupportApi(hostUrl, authorization),
		webhookApi: zendesk_webhook_api.NewWebhookApi(hostUrl, authorization),
	}

	resp.DataSourceData = providerData
	resp.ResourceData = providerData
	tflog.Info(ctx, "Zendesk Provider configured successfully")
}

func (p *zendeskProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewCustomStatusResource,
		NewWebhookResource,
	}
}

func (p *zendeskProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	// no data sources yet
	return nil
}

// New is a helper function to simplify provider server and testing implementation.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &zendeskProvider{
			version: version,
		}
	}
}
