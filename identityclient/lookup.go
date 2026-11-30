package identityclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// MaxLookup is the most ids one Lookup may ask for.
const MaxLookup = 200

// LookupRequest is the body of daml-escrow-identity's
// POST /api/v1/identities/lookup.
type LookupRequest struct {
	// IDs are ledger party ids or ledger user ids, mixed.
	IDs []string `json:"ids"`
}

// LookupResponse is its reply.
type LookupResponse struct {
	Identities []Identity `json:"identities"`
}

// Lookup returns the identities whose damlPartyId or damlUserId is one of
// ids, for labelling a contract's counterparties (daml-escrow PLAN.md
// 112.1.6; `identity:read`). Unknown ids are left out, so a caller can't
// tell an unknown id from one it may not see. It replaces listing the whole
// directory. At most MaxLookup ids; none asks nothing.
func (c *Client) Lookup(ctx context.Context, ids []string) ([]Identity, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if len(ids) > MaxLookup {
		return nil, fmt.Errorf("identityclient: lookup of %d ids, more than %d", len(ids), MaxLookup)
	}
	body, err := json.Marshal(LookupRequest{IDs: ids})
	if err != nil {
		return nil, fmt.Errorf("identityclient: marshalling lookup request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/identities/lookup", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("identityclient: building lookup request: %w", err)
	}
	if err := c.authorize(req); err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("identityclient: calling daml-escrow-identity: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("identityclient: lookup returned status %d", resp.StatusCode)
	}
	var out LookupResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("identityclient: decoding lookup response: %w", err)
	}
	return out.Identities, nil
}
