package authn

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
)

// TokenVerifier turns a raw bearer token into a Principal.
type TokenVerifier interface {
	Verify(ctx context.Context, rawToken string) (Principal, error)
}

// OIDCVerifier verifies access tokens from the environment's main provider
// (Okta or Keycloak, daml-escrow docs/AUTH_PROVIDERS.md): signature against its JWKS, issuer, audience and expiry.
type OIDCVerifier struct {
	verifier *oidc.IDTokenVerifier
	// userInfo, when set, asks the provider whether an email is verified
	// when the token doesn't say (WithUserInfoEmailVerified).
	userInfo *userInfoEmail
}

// VerifierOption configures NewOIDCVerifier.
type VerifierOption func(*verifierOptions)

type verifierOptions struct {
	discoveryURL string
	userInfo     bool
}

// WithDiscoveryURL reads the provider's discovery document and keys from url
// instead of from the issuer: the same provider at an address the service
// reaches directly (an in-cluster Keycloak whose public hostname is the
// issuer; daml-escrow PLAN.md 112.1.3). The document must still name issuer,
// and every token must still carry it. Empty: discover from the issuer.
func WithDiscoveryURL(url string) VerifierOption {
	return func(o *verifierOptions) { o.discoveryURL = url }
}

// NewOIDCVerifier discovers issuer's keys and checks tokens for audience.
func NewOIDCVerifier(ctx context.Context, issuer, audience string, opts ...VerifierOption) (*OIDCVerifier, error) {
	var o verifierOptions
	for _, opt := range opts {
		opt(&o)
	}
	provider, err := discoverProvider(ctx, issuer, o.discoveryURL)
	if err != nil {
		return nil, err
	}
	v := &OIDCVerifier{verifier: provider.Verifier(&oidc.Config{ClientID: audience})}
	if o.userInfo {
		v.userInfo = newUserInfoEmail(provider)
	}
	return v, nil
}

func discoverProvider(ctx context.Context, issuer, discoveryURL string) (*oidc.Provider, error) {
	if discoveryURL == "" || strings.TrimRight(discoveryURL, "/") == strings.TrimRight(issuer, "/") {
		provider, err := oidc.NewProvider(ctx, issuer)
		if err != nil {
			return nil, fmt.Errorf("authn: discover issuer: %w", err)
		}
		return provider, nil
	}
	// go-oidc takes the issuer from the context and then skips comparing it
	// with the document's, so compare here: another provider at that address
	// must not be trusted as this one.
	provider, err := oidc.NewProvider(oidc.InsecureIssuerURLContext(ctx, issuer), discoveryURL)
	if err != nil {
		return nil, fmt.Errorf("authn: discover issuer at %s: %w", discoveryURL, err)
	}
	var doc struct {
		Issuer string `json:"issuer"`
	}
	if err := provider.Claims(&doc); err != nil {
		return nil, fmt.Errorf("authn: read discovery document at %s: %w", discoveryURL, err)
	}
	if strings.TrimRight(doc.Issuer, "/") != strings.TrimRight(issuer, "/") {
		return nil, fmt.Errorf("authn: the discovery document at %s names issuer %q, not %q", discoveryURL, doc.Issuer, issuer)
	}
	return provider, nil
}

func uniqueScopes(lists ...[]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range lists {
		for _, s := range l {
			if s != "" && !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// Verify checks rawToken and returns its principal (before any client policy).
func (v *OIDCVerifier) Verify(ctx context.Context, rawToken string) (Principal, error) {
	c, err := v.VerifyClaims(ctx, rawToken)
	if err != nil {
		return Principal{}, err
	}
	return c.Principal(), nil
}

// VerifyClaims checks rawToken and returns all its claims, for a service
// that reads more than the Principal carries.
func (v *OIDCVerifier) VerifyClaims(ctx context.Context, rawToken string) (Claims, error) {
	tok, err := v.verifier.Verify(ctx, rawToken)
	if err != nil {
		return Claims{}, fmt.Errorf("authn: verify token: %w", err)
	}
	c, err := ClaimsFromToken(tok)
	if err != nil {
		return Claims{}, err
	}
	if v.userInfo != nil && c.Email != "" && c.EmailVerified == nil {
		c.EmailVerified = v.userInfo.verified(ctx, rawToken, c.Email, tok.Expiry)
	}
	return c, nil
}

// ClaimsFromToken normalizes a token go-oidc has verified.
func ClaimsFromToken(tok *oidc.IDToken) (Claims, error) {
	var payload json.RawMessage
	if err := tok.Claims(&payload); err != nil {
		return Claims{}, fmt.Errorf("authn: read claims: %w", err)
	}
	return DecodeClaims(tok.Issuer, tok.Subject, payload)
}

// Principal is the caller the claims describe, before any client policy.
func (c Claims) Principal() Principal {
	return Principal{Subject: c.Subject, Email: c.Email, Scopes: c.Scopes, ClientID: c.ClientID, Claims: c}
}

// NewOIDCVerifierWithKeys checks tokens against a fixed key set instead of
// discovering issuer's: for tests, here and in consumers (oidc.StaticKeySet).
func NewOIDCVerifierWithKeys(issuer, audience string, keys oidc.KeySet) *OIDCVerifier {
	return &OIDCVerifier{verifier: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: audience})}
}
