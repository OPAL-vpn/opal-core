// Package session describes who the user is to the server: a sign-in that is
// waiting for confirmation and the session it turns into.
//
// EmailSignIn or TelegramSignIn begins a sign-in. The server checks the code or
// the confirmation and gives tokens; NewTokens and SignIn.Confirm turn them into
// a Session. On the next start Restore brings it back from storage. Before a
// request, if Session.NeedsRefresh says so, get a new pair and give it to
// Session.Renew.
//
// The package holds the rules only: adapters talk to the server and save the
// tokens. Nothing here is synchronised between goroutines.
package session

import (
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/fault"
	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
)

const (
	// ErrIncompleteTokens means that one token of the pair or the expiry is
	// missing.
	ErrIncompleteTokens = fault.Code("tokens-incomplete")
	// ErrNotSignedIn means there is no session: the user never signed in or
	// has signed out.
	ErrNotSignedIn = fault.Code("not-signed-in")
)

// refreshAhead is how long before its expiry an access token is replaced, so
// that it does not run out on the way to the server.
const refreshAhead = 30 * time.Second

// Tokens is the pair of tokens that proves a session to the server. The server
// issues them together and they are replaced together. Do not compare values with
// ==: it compares addresses of secrets, not their text.
type Tokens struct {
	access          secret.Value
	refresh         secret.Value
	accessExpiresAt time.Time
}

// NewTokens puts a pair together. Without both tokens and the expiry it returns
// ErrIncompleteTokens.
func NewTokens(access, refresh secret.Value, accessExpiresAt time.Time) (Tokens, error) {
	t := Tokens{access: access, refresh: refresh, accessExpiresAt: wallClock(accessExpiresAt)}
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

// Restore brings back a session that was saved earlier. For the zero Tokens it
// returns ErrIncompleteTokens.
func Restore(t Tokens) (Session, error) {
	if !t.complete() {
		return Session{}, ErrIncompleteTokens
	}

	return Session{tokens: t}, nil
}

// Tokens returns the current pair.
func (s Session) Tokens() Tokens { return s.tokens }

// NeedsRefresh reports whether the access token has expired or will within 30
// seconds: get a new pair before the next request.
func (s Session) NeedsRefresh(now time.Time) bool {
	return !now.Before(s.tokens.accessExpiresAt.Add(-refreshAhead))
}

// Renew replaces both tokens with a new pair. For the zero Tokens it returns
// ErrIncompleteTokens and keeps the old pair; for the zero Session it returns
// ErrNotSignedIn, so a refresh that ends after a sign-out does not undo it.
func (s *Session) Renew(t Tokens) error {
	if !s.tokens.complete() {
		return ErrNotSignedIn
	}

	if !t.complete() {
		return ErrIncompleteTokens
	}

	s.tokens = t

	return nil
}

// wallClock drops the reading of the monotonic clock. That clock may stand still
// while the machine sleeps, and a deadline has to pass during sleep too.
func wallClock(t time.Time) time.Time { return t.Round(0) }
