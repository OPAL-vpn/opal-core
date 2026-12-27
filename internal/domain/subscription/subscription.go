// Package subscription describes what the user has paid for: the profiles they
// may connect with and the moment this ends.
//
// NewProfile and New put a subscription together from what the server sent;
// Subscription.Choose gives the profile to connect with. All values here are
// immutable, so they may be shared between goroutines.
package subscription

import (
	"slices"
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/fault"
)

const (
	// ErrExpired means the subscription has ended and has to be renewed.
	ErrExpired = fault.Code("subscription-expired")
	// ErrIncomplete means a subscription without an expiry or without
	// profiles.
	ErrIncomplete = fault.Code("subscription-incomplete")
	// ErrDuplicateProfile means two profiles with one name: a choice by name
	// would be ambiguous.
	ErrDuplicateProfile = fault.Code("duplicate-profile")
	// ErrProfileNotFound means there is no profile with this name.
	ErrProfileNotFound = fault.Code("profile-not-found")
)

// Subscription is a set of profiles that works until a certain moment. The
// zero value has expired.
type Subscription struct {
	expiresAt time.Time
	profiles  []Profile
}

// New puts a subscription together. It returns ErrIncomplete without an expiry
// or without profiles, ErrDuplicateProfile if two names are the same, and
// ErrIncompleteProfile for a zero Profile. Names are compared as they are,
// letter case included.
func New(expiresAt time.Time, profiles []Profile) (Subscription, error) {
	if expiresAt.IsZero() || len(profiles) == 0 {
		return Subscription{}, ErrIncomplete
	}

	seen := make(map[string]bool, len(profiles))
	for _, p := range profiles {
		if !p.complete() {
			return Subscription{}, ErrIncompleteProfile
		}

		if seen[p.name] {
			return Subscription{}, ErrDuplicateProfile
		}

		seen[p.name] = true
	}

	// Round drops the reading of the monotonic clock. That clock may stand still
	// while the machine sleeps, and a subscription ends during sleep too.
	return Subscription{expiresAt: expiresAt.Round(0), profiles: slices.Clone(profiles)}, nil
}

// ExpiresAt returns the moment the subscription ends.
func (s Subscription) ExpiresAt() time.Time { return s.expiresAt }

// Expired reports whether the subscription has ended. It ends at the very
// moment of its expiry.
func (s Subscription) Expired(now time.Time) bool { return !now.Before(s.expiresAt) }

// Profiles returns all profiles in the order the server gave them, also when
// the subscription has expired. To connect, take a profile from Choose.
func (s Subscription) Profiles() []Profile { return slices.Clone(s.profiles) }

// Choose returns the profile to connect with. From an expired subscription it
// returns ErrExpired, whatever the name; otherwise ErrProfileNotFound if there
// is no such name.
func (s Subscription) Choose(name string, now time.Time) (Profile, error) {
	if s.Expired(now) {
		return Profile{}, ErrExpired
	}

	for _, p := range s.profiles {
		if p.name == name {
			return p, nil
		}
	}

	return Profile{}, ErrProfileNotFound
}
