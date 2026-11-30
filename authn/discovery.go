// discovery.go reads a provider's OpenID Connect discovery document, so
// every endpoint comes from the provider itself rather than from a path built
// by hand (Okta's /v1/token is not Keycloak's; docs/AUTH_PROVIDERS.md).
package authn

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Metadata is the part of a discovery document the platform uses.
type Metadata struct {
	Issuer                      string `json:"issuer"`
	TokenEndpoint               string `json:"token_endpoint"`
	DeviceAuthorizationEndpoint string `json:"device_authorization_endpoint"`
}

// Discover fetches issuer's discovery document. The document must name the
// same issuer (OpenID Connect Discovery 1.0, section 4.3) and a token
// endpoint. A nil client uses a 15-second timeout.
func Discover(ctx context.Context, client *http.Client, issuer string) (Metadata, error) {
	return DiscoverAt(ctx, client, issuer, issuer)
}

// DiscoverAt fetches issuer's discovery document from url instead: the same
// provider at an address the service reaches directly (WithDiscoveryURL).
// The document must still name issuer. An empty url is issuer.
func DiscoverAt(ctx context.Context, client *http.Client, url, issuer string) (Metadata, error) {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	if url == "" {
		url = issuer
	}
	base := strings.TrimRight(issuer, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(url, "/")+"/.well-known/openid-configuration", nil)
	if err != nil {
		return Metadata{}, fmt.Errorf("oidc discovery request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return Metadata{}, fmt.Errorf("oidc discovery: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return Metadata{}, fmt.Errorf("oidc discovery: status %d", resp.StatusCode)
	}
	var m Metadata
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return Metadata{}, fmt.Errorf("oidc discovery: read document: %w", err)
	}
	if strings.TrimRight(m.Issuer, "/") != base {
		return Metadata{}, fmt.Errorf("oidc discovery: the document names issuer %q, not %q", m.Issuer, issuer)
	}
	if m.TokenEndpoint == "" {
		return Metadata{}, fmt.Errorf("oidc discovery: no token_endpoint")
	}
	return m, nil
}
