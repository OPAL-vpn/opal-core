package connection_test

import (
	"errors"
	"net/netip"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/OPAL-vpn/opal-core/internal/domain/connection"
	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
	"github.com/OPAL-vpn/opal-core/internal/domain/subscription"
)

var (
	expiry = time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)
	before = expiry.Add(-time.Hour)
)

func TestConnect(t *testing.T) {
	paid := subscriptionWith(t, "data")
	proxy := connection.DefaultProxy()

	for name, c := range map[string]struct {
		choice string
		proxy  connection.Proxy
		now    time.Time
		want   error
	}{
		"allowed":         {"one", proxy, before, nil},
		"expired":         {"one", proxy, expiry, subscription.ErrExpired},
		"unknown profile": {"three", proxy, before, subscription.ErrProfileNotFound},
		"no proxy":        {"one", connection.Proxy{}, before, connection.ErrNotLoopback},
		"nothing right":   {"three", connection.Proxy{}, expiry, connection.ErrNotLoopback},
	} {
		var conn connection.Connection
		if err := conn.Connect(paid, c.choice, c.proxy, c.now); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
		if conn.Up() != (c.want == nil) {
			t.Errorf("%s: up is %v", name, conn.Up())
		}
	}
}

func TestConnectWhileUp(t *testing.T) {
	proxy := connection.DefaultProxy()

	for name, c := range map[string]struct {
		data   string
		choice string
		proxy  connection.Proxy
		now    time.Time
		want   error
	}{
		"the same thing":  {"data", "one", proxy, before, connection.ErrAlreadyConnected},
		"another profile": {"data", "two", proxy, before, connection.ErrConnectedToOther},
		"another proxy":   {"data", "one", otherProxy(t), before, connection.ErrConnectedToOther},
		"new content":     {"new data", "one", proxy, before, connection.ErrConnectedToOther},
		"unknown profile": {"data", "three", proxy, before, subscription.ErrProfileNotFound},
		"expired":         {"data", "one", proxy, expiry, subscription.ErrExpired},
	} {
		conn := connected(t)
		if err := conn.Connect(subscriptionWith(t, c.data), c.choice, c.proxy, c.now); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
		if conn.Profile().Name() != "one" || conn.Proxy() != proxy {
			t.Errorf("%s: a refused command changed the connection", name)
		}
	}
}

func TestUpdate(t *testing.T) {
	renamed, err := subscription.NewProfile("renamed", subscription.XrayJSON, secret.New("data"))
	if err != nil {
		t.Fatal(err)
	}
	withoutOne, err := subscription.New(expiry, []subscription.Profile{renamed})
	if err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct {
		to   subscription.Subscription
		now  time.Time
		want error
		data string
	}{
		"new content":     {subscriptionWith(t, "new data"), before, nil, "new data"},
		"nothing new":     {subscriptionWith(t, "data"), before, nil, "data"},
		"expired":         {subscriptionWith(t, "new data"), expiry, subscription.ErrExpired, "data"},
		"profile is gone": {withoutOne, before, subscription.ErrProfileNotFound, "data"},
	} {
		conn := connected(t)
		if err := conn.Update(c.to, c.now); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
		if !conn.Up() || conn.Profile().Name() != "one" || conn.Proxy() != connection.DefaultProxy() {
			t.Errorf("%s: the connection must stay up, on its profile and its addresses", name)
		}
		if !conn.Profile().Data().Equal(secret.New(c.data)) {
			t.Errorf("%s: wrong content of the profile", name)
		}
	}
}

func TestUpdateWhileDown(t *testing.T) {
	var down connection.Connection
	if err := down.Update(subscriptionWith(t, "data"), before); !errors.Is(err, connection.ErrNotConnected) || down.Up() {
		t.Errorf("while down: got %v, up %v", err, down.Up())
	}
}

func TestDisconnectForEveryReason(t *testing.T) {
	for _, why := range []connection.Reason{
		connection.Requested, connection.SubscriptionExpired, connection.SessionRevoked, connection.EngineFailed,
	} {
		conn := connected(t)
		if err := conn.Disconnect(why); err != nil || conn.Reason() != why {
			t.Errorf("%s: got error %v, reason %q", why, err, conn.Reason())
		}
	}
}

func TestDisconnect(t *testing.T) {
	conn := connected(t)

	if err := conn.Disconnect("because"); !errors.Is(err, connection.ErrUnknownReason) || !conn.Up() {
		t.Errorf("unknown reason: got %v, up %v", err, conn.Up())
	}
	if err := conn.Disconnect(connection.SubscriptionExpired); err != nil || conn.Up() {
		t.Errorf("got %v, up %v", err, conn.Up())
	}
	if err := conn.Disconnect(connection.Requested); !errors.Is(err, connection.ErrNotConnected) {
		t.Errorf("twice: got %v, want %v", err, connection.ErrNotConnected)
	}
	if conn.Reason() != connection.SubscriptionExpired {
		t.Errorf("the first reason stays, got %q", conn.Reason())
	}

	if err := conn.Connect(subscriptionWith(t, "data"), "one", connection.DefaultProxy(), before); err != nil {
		t.Fatal(err)
	}
	if conn.Reason() != "" {
		t.Errorf("a connection that is up has no reason to be down, got %q", conn.Reason())
	}
}

func TestAlwaysValid(t *testing.T) {
	proxies := []connection.Proxy{{}, connection.DefaultProxy(), otherProxy(t)}
	paid := []subscription.Subscription{{}, subscriptionWith(t, "data"), subscriptionWith(t, "new data")}
	reasons := []connection.Reason{
		"", "because",
		connection.Requested, connection.SubscriptionExpired, connection.SessionRevoked, connection.EngineFailed,
	}

	rapid.Check(t, func(t *rapid.T) {
		var conn, last connection.Connection
		var err error

		t.Repeat(map[string]func(*rapid.T){
			"connect": func(t *rapid.T) {
				last = conn
				err = conn.Connect(
					rapid.SampledFrom(paid).Draw(t, "subscription"),
					rapid.SampledFrom([]string{"one", "two", "three"}).Draw(t, "profile"),
					rapid.SampledFrom(proxies).Draw(t, "proxy"),
					rapid.SampledFrom([]time.Time{before, expiry}).Draw(t, "now"),
				)
			},
			"update": func(t *rapid.T) {
				last = conn
				err = conn.Update(
					rapid.SampledFrom(paid).Draw(t, "subscription"),
					rapid.SampledFrom([]time.Time{before, expiry}).Draw(t, "now"),
				)
			},
			"disconnect": func(t *rapid.T) {
				last = conn
				err = conn.Disconnect(rapid.SampledFrom(reasons).Draw(t, "reason"))
			},
			"": func(t *rapid.T) {
				if err != nil && conn != last {
					t.Fatalf("%v changed the connection", err)
				}
				if problem := invalid(conn); problem != "" {
					t.Fatal(problem)
				}
			},
		})
	})
}

// invalid says what is wrong with the state of a connection, if anything.
func invalid(conn connection.Connection) string {
	nothing := conn.Profile() == subscription.Profile{} && conn.Proxy() == connection.Proxy{}

	switch {
	case !conn.Up() && !nothing:
		return "down, but holds a profile or a proxy"
	case !conn.Up():
		return ""
	case conn.Profile().Name() != "one" && conn.Profile().Name() != "two":
		return "up with a profile no subscription has"
	case !conn.Proxy().SOCKS().Addr().IsLoopback() || !conn.Proxy().HTTP().Addr().IsLoopback():
		return "up and listening outside loopback"
	case conn.Reason() != "":
		return "up, but has a reason to be down"
	}

	return ""
}

func connected(t *testing.T) connection.Connection {
	t.Helper()

	var conn connection.Connection
	if err := conn.Connect(subscriptionWith(t, "data"), "one", connection.DefaultProxy(), before); err != nil {
		t.Fatal(err)
	}

	return conn
}

func otherProxy(t *testing.T) connection.Proxy {
	t.Helper()

	p, err := connection.NewProxy(netip.MustParseAddrPort("127.0.0.1:1"), netip.MustParseAddrPort("127.0.0.1:2"))
	if err != nil {
		t.Fatal(err)
	}

	return p
}

// subscriptionWith has two profiles, "one" and "two", both with the given data.
func subscriptionWith(t *testing.T, data string) subscription.Subscription {
	t.Helper()

	profiles := make([]subscription.Profile, 0, 2)
	for _, name := range []string{"one", "two"} {
		p, err := subscription.NewProfile(name, subscription.XrayJSON, secret.New(data))
		if err != nil {
			t.Fatal(err)
		}
		profiles = append(profiles, p)
	}

	s, err := subscription.New(expiry, profiles)
	if err != nil {
		t.Fatal(err)
	}

	return s
}
