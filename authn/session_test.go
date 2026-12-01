package authn

import (
	"strings"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

func TestSessionTokens_RoundTrip(t *testing.T) {
	st, err := NewSessionTokens([]byte("0123456789abcdef0123456789abcdef"), "daml-escrow-platform", "daml-escrow")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	tok, err := st.Mint(Session{Subject: "u-1", Email: "a@example.test", Scopes: []string{"escrow:read", "escrow:write"},
		Role: "Depositor", OriginDomain: "wallet.devlocal", AuthMethod: "wallet"}, now, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.Verify(tok, now)
	if err != nil {
		t.Fatal(err)
	}
	if c.Issuer != "daml-escrow-platform" || c.Subject != "u-1" || c.Email != "a@example.test" || c.Role != "Depositor" ||
		c.OriginDomain != "wallet.devlocal" || c.AuthMethod != "wallet" || strings.Join(c.Scopes, " ") != "escrow:read escrow:write" {
		t.Fatalf("claims %+v", c)
	}
}

func TestSessionTokens_Refusals(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	st, _ := NewSessionTokens(key, "iss-a", "aud-a")
	now := time.Now()
	good, _ := st.Mint(Session{Subject: "u-1"}, now, time.Minute)

	other, _ := NewSessionTokens([]byte("another key, another key, another"), "iss-a", "aud-a")
	otherIss, _ := NewSessionTokens(key, "iss-b", "aud-a")
	otherAud, _ := NewSessionTokens(key, "iss-a", "aud-b")

	sign := func(alg jose.SignatureAlgorithm, k any, c jwt.Claims) string {
		s, err := jose.NewSigner(jose.SigningKey{Algorithm: alg, Key: k}, nil)
		if err != nil {
			t.Fatal(err)
		}
		tok, err := jwt.Signed(s).Claims(c).Serialize()
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	noExpiry := sign(jose.HS256, key, jwt.Claims{Issuer: "iss-a", Subject: "u-1", Audience: jwt.Audience{"aud-a"}})
	noSubject := sign(jose.HS256, key, jwt.Claims{Issuer: "iss-a", Audience: jwt.Audience{"aud-a"}, Expiry: jwt.NewNumericDate(now.Add(time.Minute))})
	hs512 := sign(jose.HS512, append(key, key...), jwt.Claims{Issuer: "iss-a", Subject: "u-1", Audience: jwt.Audience{"aud-a"}, Expiry: jwt.NewNumericDate(now.Add(time.Minute))})

	for name, c := range map[string]struct {
		st  *SessionTokens
		tok string
		at  time.Time
	}{
		"another key":       {other, good, now},
		"another issuer":    {otherIss, good, now},
		"another audience":  {otherAud, good, now},
		"expired":           {st, good, now.Add(2 * time.Minute)},
		"no expiry":         {st, noExpiry, now},
		"no subject":        {st, noSubject, now},
		"another algorithm": {st, hs512, now},
		"not a token":       {st, "a.b.c", now},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := c.st.Verify(c.tok, c.at); err == nil {
				t.Fatal("accepted")
			}
		})
	}

	if _, err := NewSessionTokens(nil, "i", "a"); err == nil {
		t.Fatal("no key accepted")
	}
	if _, err := st.Mint(Session{}, now, time.Minute); err == nil {
		t.Fatal("a session without a subject was minted")
	}
}

func TestUnverifiedIssuer(t *testing.T) {
	st, _ := NewSessionTokens([]byte("0123456789abcdef0123456789abcdef"), "https://idp.example/realms/x", "aud")
	tok, _ := st.Mint(Session{Subject: "u"}, time.Now(), time.Minute)
	if iss, err := UnverifiedIssuer(tok); err != nil || iss != "https://idp.example/realms/x" {
		t.Fatalf("iss %q, %v", iss, err)
	}
	for _, bad := range []string{"", "a.b", "a.!!!.c", "a.bm90IGpzb24.c"} {
		if _, err := UnverifiedIssuer(bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}

// An IdP's token never claims a service's session method.
func TestDecodeClaims_IgnoresAuthMethod(t *testing.T) {
	c, err := DecodeClaims("https://idp.example", "u", []byte(`{"auth_method":"wallet"}`))
	if err != nil || c.AuthMethod != "" {
		t.Fatalf("auth method %q, %v", c.AuthMethod, err)
	}
}
