// Package subscription describes what the user has paid for: the profiles they
// may connect with and the moment this ends.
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

// New puts a subscription together. It needs an expiry and at least one
// profile, and the names of the profiles must differ.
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

	return Subscription{expiresAt: expiresAt, profiles: slices.Clone(profiles)}, nil
}

// ExpiresAt returns the moment the subscription ends.
func (s Subscription) ExpiresAt() time.Time { return s.expiresAt }

// Expired reports whether the subscription has ended. It ends at the very
// moment of its expiry.
func (s Subscription) Expired(now time.Time) bool { return !now.Before(s.expiresAt) }

// Profiles returns all profiles in the order the server gave them, also when
// the subscription has expired. To connect, take a profile from Choose.
func (s Subscription) Profiles() []Profile { return slices.Clone(s.profiles) }

// Choose returns the profile to connect with. An expired subscription gives
// none, whatever the name.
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
