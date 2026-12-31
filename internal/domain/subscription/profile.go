package subscription

import (
	"github.com/OPAL-vpn/opal-core/internal/domain/fault"
	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
)

// ErrIncompleteProfile means a profile without a name, a format or data.
const ErrIncompleteProfile = fault.Code("profile-incomplete")

// Format says how the data of a profile is written. An engine reads the label
// to learn whether it understands the data.
type Format string

// XrayJSON is a configuration of xray-core in JSON.
const XrayJSON Format = "xray-json"

// Profile is one way to connect: a name for the user and data for the engine.
// Nothing but the engine looks inside the data. Compare profiles by Name and
// SameContent, not with ==: it compares addresses of secrets, not their text.
type Profile struct {
	name   string
	format Format
	data   secret.Value
}

// NewProfile puts a profile together. Without a name, a format or data it
// returns ErrIncompleteProfile.
func NewProfile(name string, format Format, data secret.Value) (Profile, error) {
	p := Profile{name: name, format: format, data: data}
	if !p.complete() {
		return Profile{}, ErrIncompleteProfile
	}

	return p, nil
}

// Name returns what the user knows the profile by. It is unique within a
// subscription.
func (p Profile) Name() string { return p.name }

// Format returns the label that tells how to read the data.
func (p Profile) Format() Format { return p.format }

// Data returns the configuration for the engine. It is a secret: it holds the
// credentials of the user.
func (p Profile) Data() secret.Value { return p.data }

// SameContent reports whether both profiles connect in the same way: the format
// and the data are equal. The name does not matter.
func (p Profile) SameContent(other Profile) bool {
	return p.format == other.format && p.data.Equal(other.data)
}

func (p Profile) complete() bool {
	return p.name != "" && p.format != "" && !p.data.Empty()
}
