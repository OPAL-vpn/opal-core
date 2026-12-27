// Package connection describes the connection of this machine: whether it is
// up, through which profile, where it listens and why it went down.
//
// The package holds the state and its rules only. It opens no sockets and
// watches nothing: the caller starts and stops the engine, and calls Disconnect
// with the reason when it learns that the connection is over. Nothing here is
// synchronised between goroutines.
package connection

import (
	"time"

	"github.com/OPAL-vpn/opal-core/internal/domain/fault"
	"github.com/OPAL-vpn/opal-core/internal/domain/subscription"
)

const (
	// ErrAlreadyConnected means the connection is up and is exactly the one
	// asked for. There is nothing to do.
	ErrAlreadyConnected = fault.Code("already-connected")
	// ErrConnectedToOther means the connection is up with another profile,
	// other profile content or another proxy. Disconnect first; for new content
	// of the same profile there is Update.
	ErrConnectedToOther = fault.Code("connected-to-another")
	// ErrNotConnected means there is nothing to disconnect.
	ErrNotConnected = fault.Code("not-connected")
	// ErrUnknownReason means a reason that is not one of the constants of this
	// package.
	ErrUnknownReason = fault.Code("unknown-reason")
)

// Reason says why a connection went down.
type Reason string

const (
	// Requested means the user asked for it.
	Requested Reason = "requested"
	// SubscriptionExpired means the subscription ended while connected.
	SubscriptionExpired Reason = "subscription-expired"
	// SessionRevoked means the server no longer accepts the session.
	SessionRevoked Reason = "session-revoked"
	// EngineFailed means the engine stopped by itself.
	EngineFailed Reason = "engine-failed"
)

// Connection is either down or up; the zero value is down. A command that
// returns an error leaves it as it was.
type Connection struct {
	up      bool
	profile subscription.Profile
	proxy   Proxy
	reason  Reason
}

// Connect brings the connection up through the named profile of the
// subscription. It checks, in this order:
//
//   - the proxy: ErrNotLoopback for the zero Proxy; use DefaultProxy if the user
//     asked for nothing special;
//   - the profile: subscription.ErrExpired or subscription.ErrProfileNotFound,
//     as subscription.Subscription.Choose returns them;
//   - the current state: ErrAlreadyConnected if the name, the content of the
//     profile and the proxy are all the same, ErrConnectedToOther if not.
func (c *Connection) Connect(s subscription.Subscription, name string, p Proxy, now time.Time) error {
	if !p.local() {
		return ErrNotLoopback
	}

	profile, err := s.Choose(name, now)
	if err != nil {
		return err
	}

	if c.up {
		if c.isThrough(profile, p) {
			return ErrAlreadyConnected
		}

		return ErrConnectedToOther
	}

	*c = Connection{up: true, profile: profile, proxy: p}

	return nil
}

// Update gives the connection a new version of the subscription. The name, the
// addresses and the state stay; the content of the profile becomes the new one.
// Restart the engine first and update once it works: until then the connection
// runs on the old content. If the content is the same, nothing changes.
//
// It returns ErrNotConnected while down, and subscription.ErrExpired or
// subscription.ErrProfileNotFound as subscription.Subscription.Choose does. The
// connection stays up then; whether to disconnect is for the caller to decide.
func (c *Connection) Update(s subscription.Subscription, now time.Time) error {
	if !c.up {
		return ErrNotConnected
	}

	profile, err := s.Choose(c.profile.Name(), now)
	if err != nil {
		return err
	}

	c.profile = profile

	return nil
}

// Disconnect takes the connection down and remembers why. It returns
// ErrUnknownReason for a reason that is not a constant of this package and
// ErrNotConnected if the connection is already down.
func (c *Connection) Disconnect(why Reason) error {
	switch why {
	case Requested, SubscriptionExpired, SessionRevoked, EngineFailed:
	default:
		return ErrUnknownReason
	}

	if !c.up {
		return ErrNotConnected
	}

	*c = Connection{reason: why}

	return nil
}

// Up reports whether the connection is up.
func (c Connection) Up() bool { return c.up }

// Profile returns the profile in use; the zero value while down.
func (c Connection) Profile() subscription.Profile { return c.profile }

// Proxy returns the local addresses that were asked for; the zero value while
// down. Port 0 stays 0 here: the engine knows which port the system picked.
func (c Connection) Proxy() Proxy { return c.proxy }

// Reason returns why the connection went down. It is empty while the
// connection is up and before the first one.
func (c Connection) Reason() Reason { return c.reason }

func (c Connection) isThrough(profile subscription.Profile, p Proxy) bool {
	return c.proxy == p && c.profile.Name() == profile.Name() && c.profile.SameContent(profile)
}
