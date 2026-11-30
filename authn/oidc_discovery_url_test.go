package authn_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vdatacloud/daml-escrow-commons/authn"
	"github.com/vdatacloud/daml-escrow-commons/authn/authntest"
)

// inCluster stands in for a provider reached at its in-cluster address whose
// issuer is a public hostname: discovery names docIssuer, and the token and
// key endpoints are on the in-cluster address (Keycloak's dynamic backchannel).
func inCluster(t *testing.T, iss *authntest.Issuer, docIssuer string) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer":                                docIssuer,
				"authorization_endpoint":                docIssuer + "/auth",
				"token_endpoint":                        srv.URL + "/token",
				"jwks_uri":                              srv.URL + "/certs",
				"id_token_signing_alg_values_supported": []string{"RS256"},
			})
		case "/certs":
			_ = json.NewEncoder(w).Encode(iss.JWKS())
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestWithDiscoveryURL_VerifiesThePublicIssuer(t *testing.T) {
	const public = "https://id.example.test/realms/tripart"
	iss := authntest.New(t, public, "daml-escrow")
	srv := inCluster(t, iss, public)

	v, err := authn.NewOIDCVerifier(context.Background(), public, "daml-escrow", authn.WithDiscoveryURL(srv.URL))
	if err != nil {
		t.Fatalf("discover through the in-cluster address: %v", err)
	}
	p, err := v.Verify(context.Background(), iss.Mint(t, "person-1", nil))
	if err != nil {
		t.Fatalf("a token naming the public issuer: %v", err)
	}
	if p.Subject != "person-1" {
		t.Fatalf("subject %q", p.Subject)
	}

	// A token naming the in-cluster address isn't the issuer's.
	other := authntest.New(t, srv.URL, "daml-escrow")
	if _, err := v.Verify(context.Background(), other.Mint(t, "person-1", map[string]any{"iss": srv.URL})); err == nil {
		t.Fatal("a token naming another issuer was accepted")
	}
}

func TestWithDiscoveryURL_RefusesAnotherProvidersDocument(t *testing.T) {
	const public = "https://id.example.test/realms/tripart"
	iss := authntest.New(t, public, "daml-escrow")
	srv := inCluster(t, iss, "https://elsewhere.example.test/realms/tripart")

	_, err := authn.NewOIDCVerifier(context.Background(), public, "daml-escrow", authn.WithDiscoveryURL(srv.URL))
	if err == nil || !strings.Contains(err.Error(), "names issuer") {
		t.Fatalf("want a refusal naming the mismatched issuer, got %v", err)
	}
}

func TestDiscoverAt_ReadsTheInClusterEndpoints(t *testing.T) {
	const public = "https://id.example.test/realms/tripart"
	srv := inCluster(t, authntest.New(t, public, "daml-escrow"), public)
	m, err := authn.DiscoverAt(context.Background(), nil, srv.URL, public)
	if err != nil {
		t.Fatal(err)
	}
	if m.TokenEndpoint != srv.URL+"/token" {
		t.Fatalf("token endpoint %q", m.TokenEndpoint)
	}
	if _, err := authn.DiscoverAt(context.Background(), nil, srv.URL, "https://elsewhere.example.test/realms/tripart"); err == nil {
		t.Fatal("a document naming another issuer was accepted")
	}
}
