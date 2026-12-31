package secret_test

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/OPAL-vpn/opal-core/internal/domain/secret"
)

// holder keeps a secret the way a domain type does: in a closed field, where
// fmt cannot see the methods of the value.
type holder struct{ token secret.Value }

type open struct{ Token secret.Value }

func TestNeverPrints(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		text := rapid.StringMatching(`[a-zA-Z]{8,40}`).Draw(t, "text")
		value := secret.New(text)

		shapes := []any{
			value, &value,
			holder{value},
			&holder{value},
			open{value},
			[]secret.Value{value},
			map[string]secret.Value{"k": value},
			[]holder{{value}},
		}

		var printed strings.Builder
		for _, shape := range shapes {
			for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d"} {
				fmt.Fprintf(&printed, verb+"\n", shape)
			}

			encoded, err := json.Marshal(shape)
			if err != nil {
				t.Fatalf("marshal %T: %v", shape, err)
			}
			printed.Write(encoded)
		}

		out := strings.ToLower(printed.String())
		if strings.Contains(out, strings.ToLower(text)) || strings.Contains(out, hex.EncodeToString([]byte(text))) {
			t.Fatalf("the secret %q got out:\n%s", text, printed.String())
		}
	})
}

func TestPlaceholder(t *testing.T) {
	value := secret.New("x")

	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%d"} {
		if got := fmt.Sprintf(verb, value); got != "[secret]" {
			t.Errorf("%s: got %q, want %q", verb, got, "[secret]")
		}
	}

	encoded, err := json.Marshal(value)
	if err != nil || string(encoded) != `"[secret]"` {
		t.Errorf("JSON: got %s, %v", encoded, err)
	}
}

func TestReveal(t *testing.T) {
	if got := secret.New("token").Reveal(); got != "token" {
		t.Errorf("got %q, want %q", got, "token")
	}
}

func TestEqual(t *testing.T) {
	if !secret.New("a").Equal(secret.New("a")) {
		t.Error("two values made from the same text must be equal")
	}
	if secret.New("a").Equal(secret.New("b")) {
		t.Error("values made from different text must differ")
	}
	if !(secret.Value{}).Equal(secret.New("")) {
		t.Error("the zero value must equal an empty secret")
	}
}

func TestZeroValue(t *testing.T) {
	var zero secret.Value

	if zero.Reveal() != "" || !zero.Empty() {
		t.Error("the zero value must be an empty secret")
	}
	if got := fmt.Sprintf("%+v", zero); got != "[secret]" {
		t.Errorf("got %q", got)
	}
	if secret.New("x").Empty() {
		t.Error("a secret with text is not empty")
	}
}
