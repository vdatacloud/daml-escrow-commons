package authn

import (
	"context"
	"fmt"
	"sync"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// ServiceClient is a service's own OAuth client, for the client-credentials
// tokens it calls other platform services with.
type ServiceClient struct {
	// Issuer is the main provider; its discovery document names the token
	// endpoint when TokenURL is empty.
	Issuer string
	// DiscoveryURL, when set, is where the discovery document is read: the
	// same provider at an address the service reaches directly
	// (WithDiscoveryURL). The document must still name Issuer.
	DiscoveryURL string
	// TokenURL overrides discovery (a provider without it, or a test).
	TokenURL     string
	ClientID     string
	ClientSecret string
	// Audience, when set, goes as the "audience" parameter (issuers that
	// target a resource that way, such as a Canton participant's).
	Audience string
	Scopes   []string
}

// TokenSource returns the client's access tokens, cached and refreshed
// before they expire (golang.org/x/oauth2). Without a TokenURL the endpoint
// is discovered on the first token, not at startup, and discovery is retried
// on each call until it succeeds, so a provider that starts after the
// service doesn't stop it.
func (c ServiceClient) TokenSource() func(context.Context) (string, error) {
	var (
		mu  sync.Mutex
		src oauth2.TokenSource
	)
	if c.TokenURL != "" {
		src = c.source(c.TokenURL)
	}
	return func(ctx context.Context) (string, error) {
		mu.Lock()
		if src == nil {
			meta, err := DiscoverAt(ctx, nil, c.DiscoveryURL, c.Issuer)
			if err != nil {
				mu.Unlock()
				return "", fmt.Errorf("authn: service client token endpoint: %w", err)
			}
			src = c.source(meta.TokenEndpoint)
		}
		s := src
		mu.Unlock()
		t, err := s.Token()
		if err != nil {
			return "", fmt.Errorf("authn: service client token: %w", err)
		}
		return t.AccessToken, nil
	}
}

func (c ServiceClient) source(tokenURL string) oauth2.TokenSource {
	cfg := clientcredentials.Config{ClientID: c.ClientID, ClientSecret: c.ClientSecret, TokenURL: tokenURL, Scopes: c.Scopes}
	if c.Audience != "" {
		cfg.EndpointParams = map[string][]string{"audience": {c.Audience}}
	}
	return cfg.TokenSource(context.Background())
}
