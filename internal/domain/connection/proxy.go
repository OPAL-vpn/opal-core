package connection

import (
	"net/netip"

	"github.com/OPAL-vpn/opal-core/internal/domain/fault"
)

const (
	// ErrNotLoopback means the proxy would be reachable from other machines.
	// It has no password, so anyone who reached it could use the connection.
	ErrNotLoopback = fault.Code("proxy-not-loopback")
	// ErrAddressConflict means SOCKS and HTTP were given one and the same
	// address.
	ErrAddressConflict = fault.Code("proxy-address-conflict")
)

// Proxy is the pair of local addresses that programs on this machine connect
// through. Port 0 means "any free port".
type Proxy struct{ socks, http netip.AddrPort }

// NewProxy returns ErrNotLoopback unless both addresses are loopback, and
// ErrAddressConflict if they are the same. Port 0 does not conflict with port 0:
// the system picks two different ones.
func NewProxy(socks, http netip.AddrPort) (Proxy, error) {
	p := Proxy{socks: canonical(socks), http: canonical(http)}
	if !p.local() {
		return Proxy{}, ErrNotLoopback
	}

	if p.socks == p.http && p.socks.Port() != 0 {
		return Proxy{}, ErrAddressConflict
	}

	return p, nil
}

// DefaultProxy listens where programs usually look for a proxy: SOCKS on port
// 1080 and HTTP on port 8080 of 127.0.0.1.
func DefaultProxy() Proxy {
	localhost := netip.AddrFrom4([4]byte{127, 0, 0, 1})

	return Proxy{
		socks: netip.AddrPortFrom(localhost, 1080),
		http:  netip.AddrPortFrom(localhost, 8080),
	}
}

// SOCKS returns the address of the SOCKS proxy.
func (p Proxy) SOCKS() netip.AddrPort { return p.socks }

// HTTP returns the address of the HTTP proxy.
func (p Proxy) HTTP() netip.AddrPort { return p.http }

func (p Proxy) local() bool {
	return p.socks.Addr().IsLoopback() && p.http.Addr().IsLoopback()
}

// canonical gives one address one spelling: 127.0.0.1 may also be written as
// an IPv6 address, and ::1 may carry a zone.
func canonical(a netip.AddrPort) netip.AddrPort {
	return netip.AddrPortFrom(a.Addr().Unmap().WithZone(""), a.Port())
}
