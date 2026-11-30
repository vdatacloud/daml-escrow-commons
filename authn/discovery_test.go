package authn

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, doc func(base string) map[string]string) string {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/realms/dev/.well-known/openid-configuration" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(doc(srv.URL + "/realms/dev"))
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/realms/dev"
}

func TestDiscover(t *testing.T) {
	iss := serve(t, func(base string) map[string]string {
		return map[string]string{"issuer": base, "token_endpoint": base + "/protocol/openid-connect/token",
			"device_authorization_endpoint": base + "/protocol/openid-connect/auth/device"}
	})
	m, err := Discover(context.Background(), nil, iss+"/")
	if err != nil {
		t.Fatal(err)
	}
	if m.TokenEndpoint != iss+"/protocol/openid-connect/token" || m.DeviceAuthorizationEndpoint != iss+"/protocol/openid-connect/auth/device" {
		t.Fatalf("metadata %+v", m)
	}
}

func TestDiscover_Refuses(t *testing.T) {
	other := serve(t, func(string) map[string]string {
		return map[string]string{"issuer": "https://elsewhere.example", "token_endpoint": "https://elsewhere.example/token"}
	})
	_, err := Discover(context.Background(), nil, other)
	wantErr(t, err, "names issuer")

	noToken := serve(t, func(base string) map[string]string { return map[string]string{"issuer": base} })
	_, err = Discover(context.Background(), nil, noToken)
	wantErr(t, err, "no token_endpoint")

	_, err = Discover(context.Background(), nil, noToken+"/missing")
	wantErr(t, err, "status 404")
}

func wantErr(t *testing.T, err error, part string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), part) {
		t.Fatalf("error %v, want one containing %q", err, part)
	}
}
