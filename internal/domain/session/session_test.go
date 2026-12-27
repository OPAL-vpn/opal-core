package session_test

import (
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
	"github.com/OPAL-vpn/opal-core/internal/domain/session"
)

func TestTokensComeInPairs(t *testing.T) {
	some, none := secret.New("token"), secret.Value{}

	for name, c := range map[string]struct {
		access, refresh secret.Value
		expiresAt       time.Time
		want            error
	}{
		"complete":   {some, some, noon, nil},
		"no access":  {none, some, noon, session.ErrIncompleteTokens},
		"no refresh": {some, none, noon, session.ErrIncompleteTokens},
		"no expiry":  {some, some, time.Time{}, session.ErrIncompleteTokens},
	} {
		if _, err := session.NewTokens(c.access, c.refresh, c.expiresAt); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
}

func TestRestore(t *testing.T) {
	tokens := tokensNamed(t, "a", noon)

	restored, err := session.Restore(tokens)
	if err != nil || !sameTokens(restored.Tokens(), tokens) {
		t.Errorf("a session is restored with its tokens, got error %v", err)
	}

	if _, err := session.Restore(session.Tokens{}); !errors.Is(err, session.ErrIncompleteTokens) {
		t.Errorf("got %v, want %v", err, session.ErrIncompleteTokens)
	}
}

func TestNeedsRefresh(t *testing.T) {
	s, err := session.Restore(tokensNamed(t, "a", noon.Add(900*time.Second)))
	if err != nil {
		t.Fatal(err)
	}

	for second, want := range map[int]bool{0: false, 869: false, 870: true, 900: true, 5000: true} {
		if got := s.NeedsRefresh(noon.Add(time.Duration(second) * time.Second)); got != want {
			t.Errorf("second %d: got %v, want %v", second, got, want)
		}
	}

	if !(session.Session{}).NeedsRefresh(noon) {
		t.Error("the zero session has no usable access token")
	}
}

// The monotonic clock stands still while the machine sleeps. A deadline that
// keeps its reading would look hours away after a night with the lid closed.
func TestDeadlinesFollowTheWallClock(t *testing.T) {
	deadline := time.Now().Add(15 * time.Minute)
	wall := deadline.Round(0)

	if got := tokensNamed(t, "a", deadline).AccessExpiresAt(); got != wall {
		t.Errorf("tokens: got %v, want %v", got, wall)
	}
	if got := emailSignIn(t, deadline).ExpiresAt(); got != wall {
		t.Errorf("e-mail: got %v, want %v", got, wall)
	}
	if got := telegramSignIn(t, deadline).ExpiresAt(); got != wall {
		t.Errorf("telegram: got %v, want %v", got, wall)
	}
}

// A refresh may finish after the user has signed out.
func TestRenewDoesNotSignIn(t *testing.T) {
	var s session.Session

	if err := s.Renew(tokensNamed(t, "a", noon)); !errors.Is(err, session.ErrNotSignedIn) {
		t.Errorf("got %v, want %v", err, session.ErrNotSignedIn)
	}
	if !sameTokens(s.Tokens(), session.Tokens{}) {
		t.Error("the tokens brought a session back")
	}
}

// Losing half of a pair signs the user out: the server accepts a refresh token
// once, so the old one is already dead when the new pair arrives.
func TestRenewIsAllOrNothing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		held := tokensNamed(t, "first", noon)
		s, err := session.Restore(held)
		if err != nil {
			t.Fatal(err)
		}

		for range rapid.IntRange(1, 10).Draw(t, "renewals") {
			next, want := session.Tokens{}, error(session.ErrIncompleteTokens)
			if rapid.Bool().Draw(t, "complete") {
				next, want = tokensNamed(t, rapid.StringMatching(`[a-z]{1,8}`).Draw(t, "name"), noon), nil
				held = next
			}

			if err := s.Renew(next); !errors.Is(err, want) {
				t.Fatalf("got %v, want %v", err, want)
			}
			if !sameTokens(s.Tokens(), held) {
				t.Fatal("the session holds a mix of old and new tokens")
			}
		}
	})
}

// fataler is what the helpers need from *testing.T and *rapid.T.
type fataler interface {
	Helper()
	Fatal(args ...any)
}

func tokensNamed(t fataler, name string, accessExpiresAt time.Time) session.Tokens {
	t.Helper()

	tokens, err := session.NewTokens(secret.New(name+"-access"), secret.New(name+"-refresh"), accessExpiresAt)
	if err != nil {
		t.Fatal(err)
	}

	return tokens
}

func sameTokens(a, b session.Tokens) bool {
	return a.Access().Equal(b.Access()) && a.Refresh().Equal(b.Refresh()) && a.AccessExpiresAt().Equal(b.AccessExpiresAt())
}
