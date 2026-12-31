package session_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
	"github.com/OPAL-vpn/opal-core/internal/domain/session"
)

var noon = time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)

func TestConfirm(t *testing.T) {
	expiresAt := noon.Add(10 * time.Minute)
	tokens := tokensNamed(t, "a", noon.Add(15*time.Minute))

	for name, c := range map[string]struct {
		signIn  session.SignIn
		tokens  session.Tokens
		askedAt time.Time
		want    error
	}{
		"in time":             {emailSignIn(t, expiresAt), tokens, noon, nil},
		"a second before":     {emailSignIn(t, expiresAt), tokens, expiresAt.Add(-time.Second), nil},
		"at the deadline":     {emailSignIn(t, expiresAt), tokens, expiresAt, session.ErrSignInExpired},
		"after the deadline":  {emailSignIn(t, expiresAt), tokens, expiresAt.Add(time.Second), session.ErrSignInExpired},
		"never started":       {session.SignIn{}, tokens, noon, session.ErrIncompleteSignIn},
		"no tokens came back": {emailSignIn(t, expiresAt), session.Tokens{}, noon, session.ErrIncompleteTokens},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := c.signIn.Confirm(c.tokens, c.askedAt)
			if !errors.Is(err, c.want) {
				t.Fatalf("got error %v, want %v", err, c.want)
			}
			if err == nil && !sameTokens(got.Tokens(), c.tokens) {
				t.Error("the session must hold the tokens it was confirmed with")
			}
		})
	}
}

func TestSignInExpired(t *testing.T) {
	s := emailSignIn(t, noon)

	if s.Expired(noon.Add(-time.Nanosecond)) || !s.Expired(noon) {
		t.Error("a sign-in expires at the very moment of its deadline")
	}
	if !(session.SignIn{}).Expired(noon) {
		t.Error("the zero sign-in cannot be confirmed, so it has expired")
	}
}

func TestSignInNeedsItsParts(t *testing.T) {
	nonce, link := secret.New("nonce"), "https://example.com/start"

	for name, start := range map[string]func() (session.SignIn, error){
		"no address":           func() (session.SignIn, error) { return session.EmailSignIn("", noon) },
		"no e-mail deadline":   func() (session.SignIn, error) { return session.EmailSignIn("user@example.com", time.Time{}) },
		"no nonce":             func() (session.SignIn, error) { return session.TelegramSignIn(secret.Value{}, link, noon) },
		"no link":              func() (session.SignIn, error) { return session.TelegramSignIn(nonce, "", noon) },
		"no telegram deadline": func() (session.SignIn, error) { return session.TelegramSignIn(nonce, link, time.Time{}) },
	} {
		if _, err := start(); !errors.Is(err, session.ErrIncompleteSignIn) {
			t.Errorf("%s: got %v, want %v", name, err, session.ErrIncompleteSignIn)
		}
	}
}

func TestSignInTellsWhatToShow(t *testing.T) {
	type shown struct {
		method        session.Method
		address, link string
		expiresAt     time.Time
	}

	for name, c := range map[string]struct {
		signIn session.SignIn
		nonce  secret.Value
		want   shown
	}{
		"email":    {emailSignIn(t, noon), secret.Value{}, shown{session.Email, "user@example.com", "", noon}},
		"telegram": {telegramSignIn(t, noon), secret.New("NONCE"), shown{session.Telegram, "", "https://example.com/start/NONCE", noon}},
		"zero":     {session.SignIn{}, secret.Value{}, shown{}},
	} {
		s := c.signIn
		if got := (shown{s.Method(), s.Address(), s.Link(), s.ExpiresAt()}); got != c.want {
			t.Errorf("%s: got %+v, want %+v", name, got, c.want)
		}
		if !s.Nonce().Equal(c.nonce) {
			t.Errorf("%s: wrong nonce", name)
		}
	}
}

// The link carries the nonce and the address is personal: neither may get into
// a log together with the structure around it.
func TestSignInKeepsItsDetailsOutOfLogs(t *testing.T) {
	printed := fmt.Sprintf("%+v %#v", []session.SignIn{emailSignIn(t, noon), telegramSignIn(t, noon)}, telegramSignIn(t, noon))

	for _, private := range []string{"user@example.com", "NONCE"} {
		if strings.Contains(printed, private) {
			t.Errorf("%q got out: %s", private, printed)
		}
	}
}

func emailSignIn(t *testing.T, expiresAt time.Time) session.SignIn {
	t.Helper()

	s, err := session.EmailSignIn("user@example.com", expiresAt)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func telegramSignIn(t *testing.T, expiresAt time.Time) session.SignIn {
	t.Helper()

	s, err := session.TelegramSignIn(secret.New("NONCE"), "https://example.com/start/NONCE", expiresAt)
	if err != nil {
		t.Fatal(err)
	}

	return s
}
