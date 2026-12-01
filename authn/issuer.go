package authn

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// UnverifiedIssuer reads a JWT's `iss` without checking anything else, so a
// router can pick the verifier for that issuer (daml-escrow's IssuerVerifier).
// Never trust anything else from it: the chosen verifier checks the token.
func UnverifiedIssuer(raw string) (string, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return "", errors.New("authn: malformed token")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("authn: malformed token payload: %w", err)
	}
	var claims struct {
		Issuer string `json:"iss"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", fmt.Errorf("authn: malformed token claims: %w", err)
	}
	return claims.Issuer, nil
}
