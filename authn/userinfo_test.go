package authn_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/vdatacloud/daml-escrow-commons/authn"
	"github.com/vdatacloud/daml-escrow-commons/authn/authntest"
)

// oktaLike is a provider whose access tokens name an email but not whether
// it is verified, and whose userinfo answers with info (nil: an error).
func oktaLike(t *testing.T, info map[string]any) (*authntest.Issuer, *atomic.Int32, string) {
	t.Helper()
	var calls atomic.Int32
	var srv *httptest.Server
	var iss *authntest.Issuer
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer": srv.URL, "authorization_endpoint": srv.URL + "/auth", "token_endpoint": srv.URL + "/token",
				"jwks_uri": srv.URL + "/certs", "userinfo_endpoint": srv.URL + "/userinfo",
				"id_token_signing_alg_values_supported": []string{"RS256"},
			})
		case "/certs":
			_ = json.NewEncoder(w).Encode(iss.JWKS())
		case "/userinfo":
			calls.Add(1)
			if r.Header.Get("Authorization") == "" || info == nil {
				http.Error(w, "no", http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(info)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	iss = authntest.New(t, srv.URL, "api://escrow")
	return iss, &calls, srv.URL
}

func verifyEmail(t *testing.T, iss *authntest.Issuer, url string, claims map[string]any, opts ...authn.VerifierOption) *bool {
	t.Helper()
	v, err := authn.NewOIDCVerifier(context.Background(), url, "api://escrow", opts...)
	if err != nil {
		t.Fatal(err)
	}
	c, err := v.VerifyClaims(context.Background(), iss.Mint(t, "joey@depositor.devlocal", claims))
	if err != nil {
		t.Fatal(err)
	}
	return c.EmailVerified
}

func TestWithUserInfoEmailVerified_AsksTheProviderOncePerToken(t *testing.T) {
	iss, calls, url := oktaLike(t, map[string]any{"sub": "00u1", "email": "Joey@depositor.devlocal", "email_verified": true})
	v, err := authn.NewOIDCVerifier(context.Background(), url, "api://escrow", authn.WithUserInfoEmailVerified())
	if err != nil {
		t.Fatal(err)
	}
	tok := iss.Mint(t, "joey@depositor.devlocal", map[string]any{"email": "joey@depositor.devlocal"})
	for range 3 {
		c, err := v.VerifyClaims(context.Background(), tok)
		if err != nil {
			t.Fatal(err)
		}
		if c.EmailVerified == nil || !*c.EmailVerified {
			t.Fatalf("email_verified %v, want the provider's true", c.EmailVerified)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("userinfo called %d times for one token, want 1", n)
	}
}

func TestWithUserInfoEmailVerified_OnlyTheProviderVouches(t *testing.T) {
	email := map[string]any{"email": "joey@depositor.devlocal"}

	// Userinfo vouches for another email: not this one.
	iss, _, url := oktaLike(t, map[string]any{"sub": "00u1", "email": "jimmy@beneficiary.devlocal", "email_verified": true})
	if got := verifyEmail(t, iss, url, email, authn.WithUserInfoEmailVerified()); got == nil || *got {
		t.Fatalf("another email's answer: %v, want false", got)
	}
	// Userinfo says unverified.
	iss, _, url = oktaLike(t, map[string]any{"sub": "00u1", "email": "joey@depositor.devlocal", "email_verified": false})
	if got := verifyEmail(t, iss, url, email, authn.WithUserInfoEmailVerified()); got == nil || *got {
		t.Fatalf("unverified at the provider: %v, want false", got)
	}
	// No answer: still unknown.
	iss, _, url = oktaLike(t, nil)
	if got := verifyEmail(t, iss, url, email, authn.WithUserInfoEmailVerified()); got != nil {
		t.Fatalf("no answer: %v, want nil", *got)
	}
}

func TestWithUserInfoEmailVerified_OnlyWhenTheTokenIsSilent(t *testing.T) {
	iss, calls, url := oktaLike(t, map[string]any{"sub": "00u1", "email": "joey@depositor.devlocal", "email_verified": true})
	// The token says: its word stands.
	if got := verifyEmail(t, iss, url, map[string]any{"email": "joey@depositor.devlocal", "email_verified": false},
		authn.WithUserInfoEmailVerified()); got == nil || *got {
		t.Fatalf("token said false: %v", got)
	}
	// No email (a service token): nothing to ask.
	if got := verifyEmail(t, iss, url, nil, authn.WithUserInfoEmailVerified()); got != nil {
		t.Fatalf("no email: %v", *got)
	}
	// Without the option: never asked.
	if got := verifyEmail(t, iss, url, map[string]any{"email": "joey@depositor.devlocal"}); got != nil {
		t.Fatalf("without the option: %v", *got)
	}
	if n := calls.Load(); n != 0 {
		t.Fatalf("userinfo called %d times, want 0", n)
	}
}
