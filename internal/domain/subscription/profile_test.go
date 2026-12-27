package subscription_test

import (
	"errors"
	"testing"

	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
	"github.com/OPAL-vpn/opal-core/internal/domain/subscription"
)

func TestNewProfile(t *testing.T) {
	data := secret.New("data")

	p, err := subscription.NewProfile("one", subscription.XrayJSON, data)
	if err != nil || p.Name() != "one" || p.Format() != subscription.XrayJSON || !p.Data().Equal(data) {
		t.Errorf("a profile keeps what it was made of, got %v, error %v", p, err)
	}

	for name, make := range map[string]func() (subscription.Profile, error){
		"no name":   func() (subscription.Profile, error) { return subscription.NewProfile("", subscription.XrayJSON, data) },
		"no format": func() (subscription.Profile, error) { return subscription.NewProfile("one", "", data) },
		"no data": func() (subscription.Profile, error) {
			return subscription.NewProfile("one", subscription.XrayJSON, secret.Value{})
		},
	} {
		if _, err := make(); !errors.Is(err, subscription.ErrIncompleteProfile) {
			t.Errorf("%s: got %v, want %v", name, err, subscription.ErrIncompleteProfile)
		}
	}
}

func TestSameContent(t *testing.T) {
	of := func(name string, format subscription.Format, data string) subscription.Profile {
		p, err := subscription.NewProfile(name, format, secret.New(data))
		if err != nil {
			t.Fatal(err)
		}

		return p
	}
	base := of("one", subscription.XrayJSON, "data")

	if !base.SameContent(of("renamed", subscription.XrayJSON, "data")) {
		t.Error("a new name does not change the content")
	}
	if base.SameContent(of("one", subscription.XrayJSON, "other data")) {
		t.Error("other data is other content")
	}
	if base.SameContent(of("one", "other-format", "data")) {
		t.Error("the same data in another format is other content")
	}
}
