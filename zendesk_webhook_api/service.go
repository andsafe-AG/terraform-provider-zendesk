package zendesk_webhook_api

import (
	"log"

	"github.com/oapi-codegen/oapi-codegen/v2/pkg/securityprovider"
)

type WebhookApi struct {
	webhookApiClient *ClientWithResponses
}

// NewWebhookApi creates the API client. authorization is the complete value of the Authorization header,
// "Basic ..." or "Bearer ...", as built by internal/auth.
func NewWebhookApi(serverUrl string, authorization string) *WebhookApi {
	securityProviderApiKey, err := securityprovider.NewSecurityProviderApiKey(
		"header",
		"Authorization",
		authorization)

	if err != nil {
		log.Fatal(err)
	}

	client, err := NewClientWithResponses(serverUrl, WithRequestEditorFn(securityProviderApiKey.Intercept))
	if err != nil {
		log.Fatal(err)
	}

	return &WebhookApi{
		webhookApiClient: client,
	}
}

func (s *WebhookApi) GetClient() *ClientWithResponses {
	return s.webhookApiClient
}
