package subscription_test

import (
	"errors"
	"testing"
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
	"github.com/OPAL-vpn/opal-core/internal/domain/subscription"
)

var noon = time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)

func TestNew(t *testing.T) {
	one, two := profile(t, "one"), profile(t, "two")

	for name, c := range map[string]struct {
		expiresAt time.Time
		profiles  []subscription.Profile
		want      error
	}{
		"complete":            {noon, []subscription.Profile{one, two}, nil},
		"no expiry":           {time.Time{}, []subscription.Profile{one}, subscription.ErrIncomplete},
		"no profiles":         {noon, nil, subscription.ErrIncomplete},
		"two of the same":     {noon, []subscription.Profile{one, two, one}, subscription.ErrDuplicateProfile},
		"a profile left zero": {noon, []subscription.Profile{one, {}}, subscription.ErrIncompleteProfile},
	} {
		if _, err := subscription.New(c.expiresAt, c.profiles); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
}

func TestChoose(t *testing.T) {
	s := subscriptionOf(t, profile(t, "one"), profile(t, "two"))

	for name, c := range map[string]struct {
		from   subscription.Subscription
		choice string
		now    time.Time
		want   error
	}{
		"its own profile":         {s, "two", noon.Add(-time.Second), nil},
		"at the expiry":           {s, "two", noon, subscription.ErrExpired},
		"after the expiry":        {s, "two", noon.Add(time.Hour), subscription.ErrExpired},
		"unknown name":            {s, "three", noon.Add(-time.Second), subscription.ErrProfileNotFound},
		"another letter case":     {s, "Two", noon.Add(-time.Second), subscription.ErrProfileNotFound},
		"unknown name, too late":  {s, "three", noon, subscription.ErrExpired},
		"the zero subscription":   {subscription.Subscription{}, "one", noon, subscription.ErrExpired},
		"the zero one, zero time": {subscription.Subscription{}, "one", time.Time{}, subscription.ErrExpired},
	} {
		got, err := c.from.Choose(c.choice, c.now)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
		if err == nil && got.Name() != c.choice {
			t.Errorf("%s: got profile %q, want %q", name, got.Name(), c.choice)
		}
		if err != nil && got != (subscription.Profile{}) {
			t.Errorf("%s: a refused choice must not give a profile", name)
		}
	}
}

func TestExpired(t *testing.T) {
	s := subscriptionOf(t, profile(t, "one"))

	if !s.ExpiresAt().Equal(noon) {
		t.Errorf("got expiry %v, want %v", s.ExpiresAt(), noon)
	}
	if s.Expired(noon.Add(-time.Nanosecond)) || !s.Expired(noon) {
		t.Error("a subscription expires at the very moment of its expiry")
	}
}

// The monotonic clock stands still while the machine sleeps, the subscription
// does not.
func TestExpiryFollowsTheWallClock(t *testing.T) {
	expiresAt := time.Now().Add(time.Hour)

	s, err := subscription.New(expiresAt, []subscription.Profile{profile(t, "one")})
	if err != nil || s.ExpiresAt() != expiresAt.Round(0) {
		t.Errorf("got %v, error %v; want %v", s.ExpiresAt(), err, expiresAt.Round(0))
	}
}

func TestProfilesAreCopied(t *testing.T) {
	given := []subscription.Profile{profile(t, "one"), profile(t, "two")}
	s := subscriptionOf(t, given...)

	given[0] = profile(t, "changed after New")
	s.Profiles()[1] = profile(t, "changed after Profiles")

	got := s.Profiles()
	if len(got) != 2 || got[0].Name() != "one" || got[1].Name() != "two" {
		t.Errorf("the subscription changed from outside: %v", got)
	}
}

func subscriptionOf(t *testing.T, profiles ...subscription.Profile) subscription.Subscription {
	t.Helper()

	s, err := subscription.New(noon, profiles)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func profile(t *testing.T, name string) subscription.Profile {
	t.Helper()

	p, err := subscription.NewProfile(name, subscription.XrayJSON, secret.New("data of "+name))
	if err != nil {
		t.Fatal(err)
	}

	return p
}
