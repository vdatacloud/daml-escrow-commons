package identityclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Invitations as daml-escrow-identity keeps them (daml-escrow PLAN.md
// 112.1.7b/c): the wire shapes of its /api/v1/invitations endpoints. An
// invitation asks one address to sign in and take a place (Target, such as
// draft:<root id>). The notice addresses the invitation by id, never by the
// address; at send time the notifier asks identity to issue a link, and
// identity returns the address with a fresh token and keeps only the token's
// hash. The address and the token are personal and secret: never log either,
// name an invitation by its id.

// Invitation statuses. Expired is reported, not stored: a pending invitation
// whose link has passed its expiry.
const (
	InvitationPending    = "pending"
	InvitationClaimed    = "claimed"
	InvitationRevoked    = "revoked"
	InvitationSuperseded = "superseded"
	InvitationExpired    = "expired"
)

// Errors the invitation calls return for identity's refusals.
var (
	// ErrInvitationNotFound: no such invitation, or an unknown link token.
	ErrInvitationNotFound = errors.New("identityclient: invitation not found")
	// ErrInvitationExpired: the link has passed its expiry.
	ErrInvitationExpired = errors.New("identityclient: invitation link expired")
	// ErrInvitationClosed: the invitation is claimed (by someone else),
	// revoked or superseded.
	ErrInvitationClosed = errors.New("identityclient: invitation closed")
	// ErrInvitationForbidden: a claim by an address the invitation isn't
	// for, or a revoke by someone other than its inviter.
	ErrInvitationForbidden = errors.New("identityclient: invitation refused for this caller")
)

// Invitation is an invitation as identity returns it.
type Invitation struct {
	ID string `json:"id"`
	// Email is the invited address (personal: never log it).
	Email string `json:"email"`
	// InvitedBy is the inviter's OIDC subject (personal: log as an auditref).
	InvitedBy string `json:"invitedBy"`
	// Context names what the invitation is for, e.g. escrow-invitation:<id>.
	// One address has at most one pending invitation per context.
	Context string `json:"context"`
	// Target is where a claim leads, e.g. draft:<root id>.
	Target       string     `json:"target,omitempty"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"createdAt"`
	LinkIssuedAt *time.Time `json:"linkIssuedAt,omitempty"`
	ExpiresAt    *time.Time `json:"expiresAt,omitempty"`
	ClaimedAt    *time.Time `json:"claimedAt,omitempty"`
	// ClaimedBy is the claimant's OIDC subject (personal).
	ClaimedBy string     `json:"claimedBy,omitempty"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
}

// CreateInvitationRequest is the body of POST /api/v1/invitations.
type CreateInvitationRequest struct {
	Email     string `json:"email"`
	InvitedBy string `json:"invitedBy"`
	Context   string `json:"context"`
	Target    string `json:"target,omitempty"`
}

// InvitationLink is what issuing a link returns: the address to send it to
// and the token to put in it. Identity keeps only the token's hash, and an
// earlier link stops working. Its String hides both.
type InvitationLink struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// String names the link by its invitation id only, so a stray %v can't print
// the address or the token.
func (l InvitationLink) String() string {
	return "InvitationLink{" + l.ID + "}"
}

// ClaimInvitationRequest is the body of POST /api/v1/invitations/claim. The
// token travels in the body, never the URL. Email is the claimant's verified
// address; identity refuses a claim by any other.
type ClaimInvitationRequest struct {
	Token   string `json:"token"`
	Subject string `json:"subject"`
	Email   string `json:"email"`
}

// SearchInvitationsRequest is the body of POST /api/v1/invitations/search.
// Every field set must match; none set is refused by identity.
type SearchInvitationsRequest struct {
	InvitedBy string   `json:"invitedBy,omitempty"`
	Target    string   `json:"target,omitempty"`
	Context   string   `json:"context,omitempty"`
	Statuses  []string `json:"statuses,omitempty"`
}

type searchInvitationsResponse struct {
	Invitations []Invitation `json:"invitations"`
}

type revokeInvitationRequest struct {
	Actor string `json:"actor"`
}

// CreateInvitation records an invitation. It is idempotent per address and
// context: while one is pending, a second call returns it. It sends nothing.
func (c *Client) CreateInvitation(ctx context.Context, in CreateInvitationRequest) (*Invitation, error) {
	var out Invitation
	if err := c.invitationCall(ctx, http.MethodPost, "/api/v1/invitations", in, &out); err != nil {
		return nil, fmt.Errorf("creating invitation: %w", err)
	}
	return &out, nil
}

// GetInvitation returns one invitation, or ErrInvitationNotFound.
func (c *Client) GetInvitation(ctx context.Context, id string) (*Invitation, error) {
	var out Invitation
	if err := c.invitationCall(ctx, http.MethodGet, invitationPath(id, ""), nil, &out); err != nil {
		return nil, fmt.Errorf("reading invitation %s: %w", id, err)
	}
	return &out, nil
}

// SearchInvitations returns the invitations matching every field set.
func (c *Client) SearchInvitations(ctx context.Context, in SearchInvitationsRequest) ([]Invitation, error) {
	var out searchInvitationsResponse
	if err := c.invitationCall(ctx, http.MethodPost, "/api/v1/invitations/search", in, &out); err != nil {
		return nil, fmt.Errorf("searching invitations: %w", err)
	}
	return out.Invitations, nil
}

// IssueInvitationLink mints a fresh link token for a pending invitation, for
// the notifier at send time. Any earlier link stops working, and the expiry
// restarts. A closed invitation gives ErrInvitationClosed.
func (c *Client) IssueInvitationLink(ctx context.Context, id string) (*InvitationLink, error) {
	var out InvitationLink
	if err := c.invitationCall(ctx, http.MethodPost, invitationPath(id, "/link"), nil, &out); err != nil {
		return nil, fmt.Errorf("issuing link for invitation %s: %w", id, err)
	}
	return &out, nil
}

// ClaimInvitation binds the invitation a link token names to the claimant.
// A second claim by the same subject returns the invitation again.
func (c *Client) ClaimInvitation(ctx context.Context, in ClaimInvitationRequest) (*Invitation, error) {
	var out Invitation
	if err := c.invitationCall(ctx, http.MethodPost, "/api/v1/invitations/claim", in, &out); err != nil {
		return nil, fmt.Errorf("claiming invitation: %w", err)
	}
	return &out, nil
}

// RevokeInvitation closes a pending invitation; only its inviter (actor, an
// OIDC subject) may.
func (c *Client) RevokeInvitation(ctx context.Context, id, actor string) (*Invitation, error) {
	var out Invitation
	if err := c.invitationCall(ctx, http.MethodPost, invitationPath(id, "/revoke"), revokeInvitationRequest{Actor: actor}, &out); err != nil {
		return nil, fmt.Errorf("revoking invitation %s: %w", id, err)
	}
	return &out, nil
}

func invitationPath(id, suffix string) string {
	return "/api/v1/invitations/" + url.PathEscape(id) + suffix
}

// invitationCall sends in (nil for no body) and decodes a 200 or 201 into
// out, mapping identity's refusals to the Err* values above.
func (c *Client) invitationCall(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("identityclient: marshalling request: %w", err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("identityclient: building request: %w", err)
	}
	if err := c.authorize(req); err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("identityclient: calling daml-escrow-identity: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
	case http.StatusNotFound:
		return ErrInvitationNotFound
	case http.StatusGone:
		return ErrInvitationExpired
	case http.StatusConflict:
		return ErrInvitationClosed
	case http.StatusForbidden:
		return ErrInvitationForbidden
	default:
		return fmt.Errorf("identityclient: daml-escrow-identity returned status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("identityclient: decoding response: %w", err)
	}
	return nil
}
