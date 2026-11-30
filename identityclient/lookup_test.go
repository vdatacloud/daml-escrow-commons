package identityclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestClient_Lookup(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/identities/lookup" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer svc" {
			t.Fatal("no service token")
		}
		var req LookupRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if !slices.Equal(req.IDs, []string{"alice::1220", "unknown::1220"}) {
			t.Fatalf("ids %v", req.IDs)
		}
		_ = json.NewEncoder(w).Encode(LookupResponse{Identities: []Identity{{DamlPartyID: "alice::1220", DisplayName: "Alice"}}})
	}))
	defer server.Close()

	c := New(server.URL, "svc")
	got, err := c.Lookup(context.Background(), []string{"alice::1220", "unknown::1220"})
	if err != nil || len(got) != 1 || got[0].DisplayName != "Alice" {
		t.Fatalf("got %+v err %v", got, err)
	}
}

func TestClient_Lookup_Limits(t *testing.T) {
	c := New("http://127.0.0.1:1", "")
	if got, err := c.Lookup(context.Background(), nil); got != nil || err != nil {
		t.Fatalf("empty lookup: %v %v", got, err)
	}
	if _, err := c.Lookup(context.Background(), make([]string, MaxLookup+1)); err == nil {
		t.Fatal("no error past MaxLookup")
	}
}

func TestClient_Lookup_Refused(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	if _, err := New(server.URL, "").Lookup(context.Background(), []string{"a"}); err == nil {
		t.Fatal("no error on 403")
	}
}
