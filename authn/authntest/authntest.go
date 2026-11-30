// Package authntest mints signed access tokens for tests, and holds the
// shapes the platform's providers give the same person's token (daml-escrow
// docs/AUTH_PROVIDERS.md, PLAN.md 112.1.8). Every service runs its
// authentication tests over Shapes, so a service that reads one provider's
// claim names and not another's fails in its own suite.
package authntest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"

	"github.com/vdatacloud/daml-escrow-commons/authn"
)

// Issuer signs tokens as URL for Audience with a key made for the test.
type Issuer struct {
	URL      string
	Audience string
	key      *rsa.PrivateKey
	signer   jose.Signer
}

// New is a test issuer.
func New(t testing.TB, url, audience string) *Issuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithType("JWT"))
	if err != nil {
		t.Fatal(err)
	}
	return &Issuer{URL: url, Audience: audience, key: key, signer: s}
}

// KeySet is the issuer's public key, for a verifier under test.
func (i *Issuer) KeySet() oidc.KeySet {
	return &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{i.key.Public()}}
}

// JWKS is the issuer's public key as a JSON Web Key Set, for a test server
// that stands in for the provider's keys endpoint.
func (i *Issuer) JWKS() jose.JSONWebKeySet {
	return jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: i.key.Public(), KeyID: "", Algorithm: string(jose.RS256), Use: "sig"}}}
}

// Verifier is a commons verifier that trusts this issuer.
func (i *Issuer) Verifier() *authn.OIDCVerifier {
	return authn.NewOIDCVerifierWithKeys(i.URL, i.Audience, i.KeySet())
}

// Mint signs claims for subject, valid for an hour. claims may override
// iss, aud, exp and iat.
func (i *Issuer) Mint(t testing.TB, subject string, claims map[string]any) string {
	t.Helper()
	now := time.Now()
	all := map[string]any{"iss": i.URL, "aud": i.Audience, "sub": subject,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix()}
	for k, v := range claims {
		all[k] = v
	}
	payload, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	jws, err := i.signer.Sign(payload)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := jws.CompactSerialize()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// The person every shape describes: an L3 sign-in at the portal by someone
// at demo-bank, granted escrow:read and escrow:write.
const (
	Subject     = "person-1"
	Email       = "bob@demo-bank.example"
	Institution = "demo-bank"
	ACRL3       = "urn:okta:loa:2fa:any"
	AuthTime    = int64(1764500000)
)

// Scopes are the scopes every shape grants, in the order Claims reports them.
var Scopes = []string{"openid", "email", "escrow:read", "escrow:write"}

// Shape is one provider's token for the person.
type Shape struct {
	// Name is the provider: okta, keycloak or dev-oidc.
	Name string
	// Claims are the token's claims as that provider states them.
	Claims map[string]any
	// Want is what authn.DecodeClaims reports, apart from Issuer and
	// Subject (the minting issuer's URL and Subject).
	Want authn.Claims
}

// Shapes are the same person's token from each provider.
func Shapes() []Shape {
	verified := true
	return []Shape{
		{
			Name: "okta",
			Claims: map[string]any{"email": Email, "scp": Scopes, "cid": "0oaEscrowPortal", "acr": ACRL3,
				"auth_time": AuthTime, "institution": Institution, "institution_groups": []string{"Institution-" + Institution}},
			Want: authn.Claims{Email: Email, Scopes: Scopes, ClientID: "0oaEscrowPortal", ACR: ACRL3, AuthTime: AuthTime,
				Institution: Institution, InstitutionGroups: []string{"Institution-" + Institution}},
		},
		{
			Name: "keycloak",
			Claims: map[string]any{"email": Email, "email_verified": true, "scope": "openid email escrow:read escrow:write",
				"azp": "escrow-portal", "acr": ACRL3, "auth_time": AuthTime,
				"organization": map[string]any{Institution: map[string]any{"id": "o-bank", "institution": []string{Institution}}}},
			Want: authn.Claims{Email: Email, EmailVerified: &verified, Scopes: Scopes, ClientID: "escrow-portal", ACR: ACRL3,
				AuthTime: AuthTime, Organizations: []authn.Organization{
					{Alias: Institution, ID: "o-bank", Attributes: map[string][]string{"institution": {Institution}}}}},
		},
		{
			// daml-escrow-commons/devoidc's user token.
			Name: "dev-oidc",
			Claims: map[string]any{"email": Email, "scp": Scopes, "cid": "dev-portal", "acr": ACRL3, "auth_time": AuthTime,
				"auth_method": "oidc", "institution": Institution, "role": "depositor", "origin_domain": "demo-bank.example"},
			Want: authn.Claims{Email: Email, Scopes: Scopes, ClientID: "dev-portal", ACR: ACRL3, AuthTime: AuthTime,
				Institution: Institution, Role: "depositor", OriginDomain: "demo-bank.example"},
		},
	}
}
