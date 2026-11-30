package authn

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// With no TokenURL the client asks the token endpoint the issuer's discovery
// document names (Keycloak's path here), discovering once.
func TestServiceClient_DiscoversTheTokenEndpoint(t *testing.T) {
	discoveries := 0
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/realms/dev/.well-known/openid-configuration":
			discoveries++
			_ = json.NewEncoder(w).Encode(map[string]string{"issuer": srv.URL + "/realms/dev",
				"token_endpoint": srv.URL + "/realms/dev/protocol/openid-connect/token"})
		case "/realms/dev/protocol/openid-connect/token":
			_ = r.ParseForm()
			if r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("scope") != "platform:directory" ||
				r.Form.Get("audience") != "participant" {
				t.Errorf("token form %v", r.Form)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"svc","token_type":"Bearer","expires_in":300}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	token := ServiceClient{Issuer: srv.URL + "/realms/dev", ClientID: "escrow-api", ClientSecret: "s",
		Audience: "participant", Scopes: []string{"platform:directory"}}.TokenSource()
	for range 2 {
		got, err := token(context.Background())
		if err != nil || got != "svc" {
			t.Fatalf("token %q err %v", got, err)
		}
	}
	if discoveries != 1 {
		t.Errorf("discovered %d times, want once", discoveries)
	}
}

func TestServiceClient_UnreachableIssuer(t *testing.T) {
	token := ServiceClient{Issuer: "http://127.0.0.1:1/realms/none", ClientID: "escrow-api"}.TokenSource()
	if _, err := token(context.Background()); err == nil {
		t.Fatal("no error from an unreachable issuer")
	}
}
