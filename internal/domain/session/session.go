// Package session describes who the user is to the server: a sign-in that is
// waiting for confirmation and the session it turns into.
package session

import (
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/fault"
	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
)

// ErrIncompleteTokens means that one token of the pair or the expiry is
// missing.
const ErrIncompleteTokens = fault.Code("tokens-incomplete")

// refreshAhead is how long before its expiry an access token is replaced, so
// that it does not run out on the way to the server.
const refreshAhead = 30 * time.Second

// Tokens is the pair of tokens that proves a session to the server. The server
// issues them together and they are replaced together.
type Tokens struct {
	access          secret.Value
	refresh         secret.Value
	accessExpiresAt time.Time
}

// NewTokens puts a pair together. Both tokens and the expiry are required.
func NewTokens(access, refresh secret.Value, accessExpiresAt time.Time) (Tokens, error) {
	t := Tokens{access: access, refresh: refresh, accessExpiresAt: accessExpiresAt}
	if !t.complete() {
		return Tokens{}, ErrIncompleteTokens
	}

	return t, nil
}

// Access returns the token sent with every request. It lives for minutes.
func (t Tokens) Access() secret.Value { return t.access }

// Refresh returns the token that is exchanged for the next pair. The server
// accepts it once.
func (t Tokens) Refresh() secret.Value { return t.refresh }

// AccessExpiresAt returns the moment the access token stops working.
func (t Tokens) AccessExpiresAt() time.Time { return t.accessExpiresAt }

func (t Tokens) complete() bool {
	return !t.access.Empty() && !t.refresh.Empty() && !t.accessExpiresAt.IsZero()
}

// Session is a signed-in user. It comes from a confirmed SignIn or from
// storage. The zero value is not signed in.
type Session struct{ tokens Tokens }

// Restore brings back a session that was saved earlier.
func Restore(t Tokens) (Session, error) {
	if !t.complete() {
		return Session{}, ErrIncompleteTokens
	}

	return Session{tokens: t}, nil
}

// Tokens returns the current pair.
func (s Session) Tokens() Tokens { return s.tokens }

// NeedsRefresh reports whether the access token has expired or is about to:
// get a new pair before the next request.
func (s Session) NeedsRefresh(now time.Time) bool {
	return !now.Before(s.tokens.accessExpiresAt.Add(-refreshAhead))
}

// Renew replaces both tokens with a new pair. If the new pair is incomplete,
// the session keeps the old one.
func (s *Session) Renew(t Tokens) error {
	if !t.complete() {
		return ErrIncompleteTokens
	}

	s.tokens = t

	return nil
}
