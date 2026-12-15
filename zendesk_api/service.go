package zendesk_api

import (
	"log"

	"github.com/oapi-codegen/oapi-codegen/v2/pkg/securityprovider"
)

type SupportApi struct {
	supportApiClient *ClientWithResponses
}

// NewSupportApi creates the API client. authorization is the complete value of the Authorization header,
// "Basic ..." or "Bearer ...", as built by internal/auth.
func NewSupportApi(serverUrl string, authorization string) *SupportApi {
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

	return &SupportApi{
		supportApiClient: client,
	}
}

func (s *SupportApi) GetClient() *ClientWithResponses {
	return s.supportApiClient
}
