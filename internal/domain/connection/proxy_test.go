package connection_test

import (
	"errors"
	"net/netip"
	"testing"

	"github.com/OPAL-vpn/opal-core/internal/domain/connection"
)

func TestNewProxyListensOnLoopbackOnly(t *testing.T) {
	loopback := at("127.0.0.1:1")

	for name, c := range map[string]struct {
		tested netip.AddrPort
		want   error
	}{
		"loopback":                 {at("127.0.0.1:1080"), nil},
		"another loopback":         {at("127.0.0.2:1080"), nil},
		"IPv6 loopback":            {at("[::1]:1080"), nil},
		"loopback written as IPv6": {asIPv6(at("127.0.0.1:1080")), nil},
		"every address":            {at("0.0.0.0:1080"), connection.ErrNotLoopback},
		"every IPv6 address":       {at("[::]:1080"), connection.ErrNotLoopback},
		"the network":              {at("192.0.2.1:1080"), connection.ErrNotLoopback},
		"the network, as IPv6":     {asIPv6(at("192.0.2.1:1080")), connection.ErrNotLoopback},
		"the IPv6 network":         {at("[2001:db8::1]:1080"), connection.ErrNotLoopback},
		"no address":               {netip.AddrPort{}, connection.ErrNotLoopback},
		"every address, as IPv6":   {asIPv6(at("0.0.0.0:1080")), connection.ErrNotLoopback},
	} {
		if _, err := connection.NewProxy(c.tested, loopback); !errors.Is(err, c.want) {
			t.Errorf("SOCKS on %s: got %v, want %v", name, err, c.want)
		}
		if _, err := connection.NewProxy(loopback, c.tested); !errors.Is(err, c.want) {
			t.Errorf("HTTP on %s: got %v, want %v", name, err, c.want)
		}
	}
}

func TestNewProxyNeedsTwoAddresses(t *testing.T) {
	socks := at("127.0.0.1:1080")

	for name, c := range map[string]struct {
		socks, http netip.AddrPort
		want        error
	}{
		"different ports":             {socks, at("127.0.0.1:8080"), nil},
		"one port, two addresses":     {socks, at("127.0.0.2:1080"), nil},
		"any free port, twice":        {at("127.0.0.1:0"), at("127.0.0.1:0"), nil},
		"the same":                    {socks, socks, connection.ErrAddressConflict},
		"the same, written as IPv6":   {socks, asIPv6(socks), connection.ErrAddressConflict},
		"the same, with an IPv6 zone": {at("[::1]:1080"), at("[::1%lo]:1080"), connection.ErrAddressConflict},
	} {
		if _, err := connection.NewProxy(c.socks, c.http); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
}

func at(address string) netip.AddrPort { return netip.MustParseAddrPort(address) }

// asIPv6 is the same IPv4 address in its IPv6 spelling.
func asIPv6(a netip.AddrPort) netip.AddrPort {
	return netip.AddrPortFrom(netip.AddrFrom16(a.Addr().As16()), a.Port())
}

func TestDefaultProxy(t *testing.T) {
	p := connection.DefaultProxy()

	if p.SOCKS() != netip.MustParseAddrPort("127.0.0.1:1080") || p.HTTP() != netip.MustParseAddrPort("127.0.0.1:8080") {
		t.Errorf("got %v and %v", p.SOCKS(), p.HTTP())
	}
	if again, err := connection.NewProxy(p.SOCKS(), p.HTTP()); err != nil || again != p {
		t.Errorf("the default must pass the same rules as any other proxy: %v", err)
	}
}
