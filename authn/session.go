package authn

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

// SessionTokens mints and verifies a service's own session tokens: HS256
// under the service's key, from issuer to audience, always expiring (e.g.
// escrow-api's wallet sessions, daml-escrow PLAN.md Phase 69 and 100). They
// are the only tokens a service signs itself; everything an IdP issues goes
// through OIDCVerifier. Commons is the one place a token is decoded
// (daml-escrow PLAN.md 112.1.8).
type SessionTokens struct {
	key              []byte
	issuer, audience string
}

// NewSessionTokens is a service's session tokens under key. An empty key,
// issuer or audience is refused: no key, no sessions.
func NewSessionTokens(key []byte, issuer, audience string) (*SessionTokens, error) {
	if len(key) == 0 {
		return nil, errors.New("authn: session tokens need a key")
	}
	if issuer == "" || audience == "" {
		return nil, errors.New("authn: session tokens need an issuer and an audience")
	}
	return &SessionTokens{key: key, issuer: issuer, audience: audience}, nil
}

// Session is what a session token states about its holder.
type Session struct {
	Subject      string
	Email        string
	Scopes       []string
	Role         string
	OriginDomain string
	AuthMethod   string
}

// sessionWire is a session's claims beyond the registered ones. Scopes go
// out as `scp`, as escrow-api's sessions always carried them.
type sessionWire struct {
	Email        string   `json:"email,omitempty"`
	Scp          []string `json:"scp,omitempty"`
	Role         string   `json:"role,omitempty"`
	OriginDomain string   `json:"origin_domain,omitempty"`
	AuthMethod   string   `json:"auth_method,omitempty"`
}

// Mint signs s as a session token valid from now for ttl.
func (t *SessionTokens) Mint(s Session, now time.Time, ttl time.Duration) (string, error) {
	if s.Subject == "" {
		return "", errors.New("authn: a session needs a subject")
	}
	if ttl <= 0 {
		return "", errors.New("authn: a session needs a lifetime")
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.HS256, Key: t.key}, (&jose.SignerOptions{}).WithType("JWT"))
	if err != nil {
		return "", fmt.Errorf("authn: session signer: %w", err)
	}
	std := jwt.Claims{
		Issuer:   t.issuer,
		Subject:  s.Subject,
		Audience: jwt.Audience{t.audience},
		IssuedAt: jwt.NewNumericDate(now),
		Expiry:   jwt.NewNumericDate(now.Add(ttl)),
	}
	extra := sessionWire{Email: s.Email, Scp: s.Scopes, Role: s.Role, OriginDomain: s.OriginDomain, AuthMethod: s.AuthMethod}
	tok, err := jwt.Signed(signer).Claims(std).Claims(extra).Serialize()
	if err != nil {
		return "", fmt.Errorf("authn: sign session: %w", err)
	}
	return tok, nil
}

// Verify checks a session token exactly as Mint makes it (HS256 under this
// key, this issuer and audience, an expiry not yet passed at now, a subject)
// and returns its claims.
func (t *SessionTokens) Verify(raw string, now time.Time) (Claims, error) {
	tok, err := jwt.ParseSigned(raw, []jose.SignatureAlgorithm{jose.HS256})
	if err != nil {
		return Claims{}, fmt.Errorf("authn: read session: %w", err)
	}
	var std jwt.Claims
	var payload json.RawMessage
	if err := tok.Claims(t.key, &std, &payload); err != nil {
		return Claims{}, fmt.Errorf("authn: session signature: %w", err)
	}
	if std.Expiry == nil {
		return Claims{}, errors.New("authn: a session token without an expiry")
	}
	if err := std.ValidateWithLeeway(jwt.Expected{Issuer: t.issuer, AnyAudience: jwt.Audience{t.audience}, Time: now}, 0); err != nil {
		return Claims{}, fmt.Errorf("authn: session claims: %w", err)
	}
	if std.Subject == "" {
		return Claims{}, errors.New("authn: a session token without a subject")
	}
	c, err := DecodeClaims(std.Issuer, std.Subject, payload)
	if err != nil {
		return Claims{}, err
	}
	var method struct {
		AuthMethod string `json:"auth_method"`
	}
	_ = json.Unmarshal(payload, &method) // DecodeClaims has read it as JSON
	c.AuthMethod = method.AuthMethod
	return c, nil
}
