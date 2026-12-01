package authn

import (
	"context"
	"crypto/sha256"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// WithUserInfoEmailVerified asks the provider, when a token names an email
// but not whether it is verified, through its userinfo endpoint with that
// same token (daml-escrow PLAN.md 112.1.4). Okta's custom authorization
// servers never put email_verified in an access token, though Okta's
// userinfo states it; without this, no Okta email is ever verified. Only the
// provider vouches, never the service: an answer for another email, or no
// answer (an error, no endpoint, a token without the openid and email
// scopes), leaves EmailVerified nil, which callers treat as unverified.
//
// One call per token, remembered until the token expires (a cache, bounded,
// never the source of anything).
func WithUserInfoEmailVerified() VerifierOption {
	return func(o *verifierOptions) { o.userInfo = true }
}

// userInfoCacheMax bounds the remembered answers; past it, expired ones go
// first, then all of them (each is only a call to ask again).
const userInfoCacheMax = 10000

type userInfoAnswer struct {
	verified bool
	until    time.Time
}

type userInfoEmail struct {
	provider *oidc.Provider
	now      func() time.Time
	mu       sync.Mutex
	answers  map[[32]byte]userInfoAnswer
}

func newUserInfoEmail(p *oidc.Provider) *userInfoEmail {
	return &userInfoEmail{provider: p, now: time.Now, answers: map[[32]byte]userInfoAnswer{}}
}

// verified is the provider's word on email for rawToken's person, or nil.
func (u *userInfoEmail) verified(ctx context.Context, rawToken, email string, expiry time.Time) *bool {
	key := sha256.Sum256([]byte(rawToken))
	now := u.now()
	u.mu.Lock()
	a, ok := u.answers[key]
	u.mu.Unlock()
	if ok && now.Before(a.until) {
		return &a.verified
	}
	info, err := u.provider.UserInfo(ctx, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: rawToken, TokenType: "Bearer"}))
	if err != nil || info.Email == "" {
		return nil
	}
	verified := info.EmailVerified && strings.EqualFold(info.Email, email)
	u.mu.Lock()
	defer u.mu.Unlock()
	if len(u.answers) >= userInfoCacheMax {
		for k, a := range u.answers {
			if !now.Before(a.until) {
				delete(u.answers, k)
			}
		}
		if len(u.answers) >= userInfoCacheMax {
			clear(u.answers)
		}
	}
	u.answers[key] = userInfoAnswer{verified: verified, until: expiry}
	return &verified
}
