package identityclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClient_Invitations_Routes(t *testing.T) {
	type seen struct{ method, path, body string }
	var got []seen
	expires := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("%s %s: no bearer token", r.Method, r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("%s %s: query string %q; invitations carry nothing in the URL", r.Method, r.URL.Path, r.URL.RawQuery)
		}
		body, _ := io.ReadAll(r.Body)
		got = append(got, seen{r.Method, r.URL.Path, string(body)})
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/invitations/search":
			_ = json.NewEncoder(w).Encode(searchInvitationsResponse{Invitations: []Invitation{{ID: "inv-1", Status: InvitationPending}}})
		case "/api/v1/invitations/inv-1/link":
			_ = json.NewEncoder(w).Encode(InvitationLink{ID: "inv-1", Email: "a@example.test", Token: "secret-token", ExpiresAt: expires})
		default:
			if r.Method == http.MethodPost && r.URL.Path == "/api/v1/invitations" {
				w.WriteHeader(http.StatusCreated)
			}
			_ = json.NewEncoder(w).Encode(Invitation{ID: "inv-1", Status: InvitationPending})
		}
	}))
	defer server.Close()
	c := New(server.URL, "tok")
	ctx := context.Background()

	if inv, err := c.CreateInvitation(ctx, CreateInvitationRequest{Email: "a@example.test", InvitedBy: "sub-1", Context: "escrow-invitation:d1", Target: "draft:d1"}); err != nil || inv.ID != "inv-1" {
		t.Fatalf("CreateInvitation = %+v, %v", inv, err)
	}
	if _, err := c.GetInvitation(ctx, "inv-1"); err != nil {
		t.Fatalf("GetInvitation: %v", err)
	}
	if list, err := c.SearchInvitations(ctx, SearchInvitationsRequest{InvitedBy: "sub-1"}); err != nil || len(list) != 1 {
		t.Fatalf("SearchInvitations = %+v, %v", list, err)
	}
	link, err := c.IssueInvitationLink(ctx, "inv-1")
	if err != nil || link.Token != "secret-token" || !link.ExpiresAt.Equal(expires) {
		t.Fatalf("IssueInvitationLink = %+v, %v", link, err)
	}
	if s := fmt.Sprintf("%v %s", *link, link); strings.Contains(s, "secret-token") || strings.Contains(s, "a@example.test") {
		t.Errorf("formatting a link printed its token or address: %s", s)
	}
	if _, err := c.ClaimInvitation(ctx, ClaimInvitationRequest{Token: "secret-token", Subject: "sub-2", Email: "a@example.test"}); err != nil {
		t.Fatalf("ClaimInvitation: %v", err)
	}
	if _, err := c.RevokeInvitation(ctx, "inv-1", "sub-1"); err != nil {
		t.Fatalf("RevokeInvitation: %v", err)
	}

	want := []struct{ method, path, bodyHas string }{
		{http.MethodPost, "/api/v1/invitations", `"target":"draft:d1"`},
		{http.MethodGet, "/api/v1/invitations/inv-1", ""},
		{http.MethodPost, "/api/v1/invitations/search", `"invitedBy":"sub-1"`},
		{http.MethodPost, "/api/v1/invitations/inv-1/link", ""},
		{http.MethodPost, "/api/v1/invitations/claim", `"token":"secret-token"`},
		{http.MethodPost, "/api/v1/invitations/inv-1/revoke", `"actor":"sub-1"`},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d calls, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].method != w.method || got[i].path != w.path || !strings.Contains(got[i].body, w.bodyHas) {
			t.Errorf("call %d = %+v, want %s %s with %s", i, got[i], w.method, w.path, w.bodyHas)
		}
	}
}

func TestClient_Invitations_Refusals(t *testing.T) {
	for status, want := range map[int]error{
		http.StatusNotFound:  ErrInvitationNotFound,
		http.StatusGone:      ErrInvitationExpired,
		http.StatusConflict:  ErrInvitationClosed,
		http.StatusForbidden: ErrInvitationForbidden,
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		c := New(server.URL, "tok")
		_, err := c.ClaimInvitation(context.Background(), ClaimInvitationRequest{Token: "t", Subject: "s", Email: "e@example.test"})
		server.Close()
		if !errors.Is(err, want) {
			t.Errorf("status %d: err = %v, want %v", status, err, want)
		}
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	_, err := New(server.URL, "tok").IssueInvitationLink(context.Background(), "inv-1")
	if err == nil || errors.Is(err, ErrInvitationNotFound) || !strings.Contains(err.Error(), "500") {
		t.Errorf("500: err = %v", err)
	}
}

func TestInvitationPath_EscapesID(t *testing.T) {
	if got := invitationPath("../x", "/link"); got != "/api/v1/invitations/..%2Fx/link" {
		t.Errorf("invitationPath = %q", got)
	}
}
