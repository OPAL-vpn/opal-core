package session

import (
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/fault"
	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
)

const (
	// ErrSignInExpired means the user did not confirm in time and has to start
	// again.
	ErrSignInExpired = fault.Code("sign-in-expired")
	// ErrIncompleteSignIn means a sign-in without an address, a link, a nonce
	// or a deadline.
	ErrIncompleteSignIn = fault.Code("sign-in-incomplete")
)

// Method is the way the user proves who they are.
type Method string

const (
	// Email sends a code to an address; the user types the code in.
	Email Method = "email"
	// Telegram gives a link to a bot; the user confirms there.
	Telegram Method = "telegram"
)

// SignIn is a sign-in that has begun and waits for the user to confirm it. The
// zero value cannot be confirmed.
type SignIn struct {
	method Method
	// contact is the address or the link. It is behind a pointer for the same
	// reason as the text of a secret.Value: the link carries the nonce, the
	// address is personal, and neither belongs in a log.
	contact   *string
	nonce     secret.Value
	expiresAt time.Time
}

// EmailSignIn begins a sign-in with the code sent to the address. Without an
// address or a deadline it returns ErrIncompleteSignIn.
func EmailSignIn(address string, expiresAt time.Time) (SignIn, error) {
	if address == "" || expiresAt.IsZero() {
		return SignIn{}, ErrIncompleteSignIn
	}

	return SignIn{method: Email, contact: &address, expiresAt: wallClock(expiresAt)}, nil
}

// TelegramSignIn begins a sign-in with a link to the bot. The nonce is what the
// server knows this sign-in by. If anything is missing, it returns
// ErrIncompleteSignIn.
func TelegramSignIn(nonce secret.Value, link string, expiresAt time.Time) (SignIn, error) {
	if nonce.Empty() || link == "" || expiresAt.IsZero() {
		return SignIn{}, ErrIncompleteSignIn
	}

	return SignIn{method: Telegram, contact: &link, nonce: nonce, expiresAt: wallClock(expiresAt)}, nil
}

// Method returns the way the user confirms this sign-in.
func (s SignIn) Method() Method { return s.method }

// Address returns where the code was sent; empty unless the method is Email.
func (s SignIn) Address() string { return s.contactFor(Email) }

// Link returns the link the user has to open; empty unless the method is
// Telegram. Show it to the user only: it carries the nonce.
func (s SignIn) Link() string { return s.contactFor(Telegram) }

// Nonce returns what the server knows this sign-in by; empty unless the method
// is Telegram.
func (s SignIn) Nonce() secret.Value { return s.nonce }

// ExpiresAt returns the moment from which the sign-in cannot be confirmed.
func (s SignIn) ExpiresAt() time.Time { return s.expiresAt }

// Expired reports whether it is too late to confirm the sign-in. Ask before
// sending a code or polling the server once more.
func (s SignIn) Expired(now time.Time) bool { return !now.Before(s.expiresAt) }

// Confirm turns the sign-in into a session with the tokens the server gave.
// askedAt is the moment the request was sent, not the moment the answer came: a
// slow answer does not cost the user the session.
//
// It returns ErrSignInExpired if askedAt is ExpiresAt or later,
// ErrIncompleteSignIn for the zero SignIn and ErrIncompleteTokens for the zero
// Tokens.
func (s SignIn) Confirm(t Tokens, askedAt time.Time) (Session, error) {
	if s.method == "" {
		return Session{}, ErrIncompleteSignIn
	}

	if s.Expired(askedAt) {
		return Session{}, ErrSignInExpired
	}

	return Restore(t)
}

func (s SignIn) contactFor(m Method) string {
	if s.method != m || s.contact == nil {
		return ""
	}

	return *s.contact
}
