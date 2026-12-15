# Initialize a Zendesk provider with an OAuth client (client credentials grant).
# The client must be confidential and must allow the requested scope.
provider "zendesk" {
  # subdomain of your Zendesk instance in https://subdomain.zendesk.com/
  account = "your-zendesk-instance"
  # identifier and secret of the OAuth client
  client_id     = "your-oauth-client-identifier"
  client_secret = var.zendesk_oauth_client_secret
  # optional, defaults to "read write"
  scope = "read write"
}

# Alternatively, authenticate with an API token. Zendesk shuts off API tokens on 2027-04-30.
# provider "zendesk" {
#   account = "your-zendesk-instance"
#   email   = "your@email.com"
#   token   = "your-api-token"
# }
