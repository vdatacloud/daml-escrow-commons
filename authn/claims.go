package authn

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Claims are an access token's claims, normalized across providers
// (daml-escrow docs/AUTH_PROVIDERS.md, the OIDC contract). This is the only
// place a platform service reads a token's claims (daml-escrow PLAN.md
// 112.1.8): Okta and Keycloak name the same things differently, and two
// services that each decoded tokens their own way drifted apart.
//
// Claims report what the token states. Decisions built on them (which
// institution a person acts for, which scopes a client may use) are the
// caller's, after decoding.
type Claims struct {
	Issuer string
	// Subject is `sub`. Log it only through an audit reference.
	Subject string
	// Email is `email`; empty on a service token. Never log it.
	Email string
	// EmailVerified is `email_verified`, nil when the token doesn't say.
	EmailVerified *bool
	// Scopes are the token's granted scopes, each once, in order: the
	// `scope` string Keycloak and the OAuth spec use, then Okta's `scp` array.
	Scopes []string
	// ClientID is the OAuth client the token was issued to: Okta's `cid`,
	// else the OIDC `azp`.
	ClientID string
	// ACR and AuthTime are the sign-in's authentication context and time
	// (step-up, daml-escrow docs/ASSURANCE_LEVELS.md).
	ACR      string
	AuthTime int64
	// Institution is the `institution` attribute claim.
	Institution string
	// InstitutionGroups are the person's Institution-<name> groups.
	InstitutionGroups []string
	// SignerRoles are a signing session's roles.
	SignerRoles []string
	// Organizations are the `organization` claim's organizations (Keycloak
	// Organizations), sorted by alias. A claim that can't be read reports
	// one zero Organization: it names something, so it counts against
	// "exactly one", but nothing can bind to it.
	Organizations []Organization
	// Role and OriginDomain are minted only by dev-oidc; no real provider
	// emits them, and they are not part of the contract.
	Role         string
	OriginDomain string
	// AuthMethod is a service's own session's `auth_method` (e.g. escrow-api's
	// "wallet"), set only by SessionTokens.Verify: an IdP's token never sets
	// it, whatever it claims.
	AuthMethod string
}

// Organization is one organization in the token's `organization` claim.
type Organization struct {
	// Alias is the organization's alias at the issuer.
	Alias string
	// ID is its id at the issuer; empty when the claim lists aliases only.
	ID string
	// Attributes are its attributes, when the mapper includes them.
	Attributes map[string][]string
}

// Attribute returns the organization's attribute name when it holds exactly
// one non-empty value.
func (o Organization) Attribute(name string) (string, bool) {
	v := o.Attributes[name]
	if len(v) == 1 && v[0] != "" {
		return v[0], true
	}
	return "", false
}

// wireClaims are the claim names on the wire, both providers' forms.
type wireClaims struct {
	Email             string          `json:"email"`
	EmailVerified     *bool           `json:"email_verified"`
	Scp               []string        `json:"scp"`
	Scope             string          `json:"scope"`
	CID               string          `json:"cid"`
	AZP               string          `json:"azp"`
	ACR               string          `json:"acr"`
	AuthTime          int64           `json:"auth_time"`
	Institution       string          `json:"institution"`
	InstitutionGroups []string        `json:"institution_groups"`
	SignerRoles       []string        `json:"signer_roles"`
	Organization      json.RawMessage `json:"organization"`
	Role              string          `json:"role"`
	OriginDomain      string          `json:"origin_domain"`
}

// DecodeClaims normalizes a verified token's claims payload. issuer and
// subject come from the verified token. It does not verify anything: call it
// only on claims whose signature, issuer, audience and expiry were checked.
func DecodeClaims(issuer, subject string, payload []byte) (Claims, error) {
	var w wireClaims
	if err := json.Unmarshal(payload, &w); err != nil {
		return Claims{}, fmt.Errorf("authn: read claims: %w", err)
	}
	return Claims{
		Issuer:            issuer,
		Subject:           subject,
		Email:             w.Email,
		EmailVerified:     w.EmailVerified,
		Scopes:            uniqueScopes(strings.Fields(w.Scope), w.Scp),
		ClientID:          cmp.Or(w.CID, w.AZP),
		ACR:               w.ACR,
		AuthTime:          w.AuthTime,
		Institution:       w.Institution,
		InstitutionGroups: w.InstitutionGroups,
		SignerRoles:       w.SignerRoles,
		Organizations:     organizationsOf(w.Organization),
		Role:              w.Role,
		OriginDomain:      w.OriginDomain,
	}, nil
}

// organizationsOf reads Keycloak's organization claim: with the mapper's
// JSON type and attributes, {alias: {"id": ..., attr: [values]}}; without,
// a list of aliases or one alias.
func organizationsOf(raw json.RawMessage) []Organization {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var byAlias map[string]map[string]json.RawMessage
	if err := json.Unmarshal(raw, &byAlias); err == nil {
		orgs := make([]Organization, 0, len(byAlias))
		for alias, fields := range byAlias {
			org := Organization{Alias: alias}
			for k, v := range fields {
				if k == "id" {
					_ = json.Unmarshal(v, &org.ID)
					continue
				}
				var vals []string
				if json.Unmarshal(v, &vals) != nil {
					var one string
					if json.Unmarshal(v, &one) != nil {
						continue
					}
					vals = []string{one}
				}
				if org.Attributes == nil {
					org.Attributes = map[string][]string{}
				}
				org.Attributes[k] = vals
			}
			orgs = append(orgs, org)
		}
		slices.SortFunc(orgs, func(a, b Organization) int { return strings.Compare(a.Alias, b.Alias) })
		return orgs
	}
	var aliases []string
	if err := json.Unmarshal(raw, &aliases); err != nil {
		var one string
		if err := json.Unmarshal(raw, &one); err != nil {
			return []Organization{{}}
		}
		aliases = []string{one}
	}
	orgs := make([]Organization, 0, len(aliases))
	for _, a := range aliases {
		orgs = append(orgs, Organization{Alias: a})
	}
	return orgs
}
