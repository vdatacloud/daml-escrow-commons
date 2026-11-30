package authn

import (
	"context"
	"encoding/json"
	"fmt"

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
}

// NewOIDCVerifier discovers issuer's keys and checks tokens for audience.
func NewOIDCVerifier(ctx context.Context, issuer, audience string) (*OIDCVerifier, error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("authn: discover issuer: %w", err)
	}
	return &OIDCVerifier{verifier: provider.Verifier(&oidc.Config{ClientID: audience})}, nil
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
	return ClaimsFromToken(tok)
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
