// Package secret holds values that must not end up in a log, an error message
// or a bug report: tokens and the contents of connection profiles.
package secret

import (
	"fmt"
	"io"
)

const placeholder = "[secret]"

// Value is a secret text. Printing it in any way gives "[secret]". The zero
// value is an empty secret.
type Value struct {
	// A pointer, not a string: fmt does not call the methods of a value kept
	// in an unexported field of another type, it prints what is inside. With a
	// string that would be the secret; with a pointer it is an address.
	text *string
}

// New hides the text.
func New(text string) Value { return Value{text: &text} }

// Reveal returns the real text. Only adapters may call it: they send the
// secret to a server or write it to storage.
func (v Value) Reveal() string { return v.plain() }

// Empty reports whether there is no text inside.
func (v Value) Empty() bool { return v.plain() == "" }

// Equal reports whether both secrets hold the same text. Do not compare values
// with ==: it compares addresses.
func (v Value) Equal(other Value) bool { return v.plain() == other.plain() }

// Format prints the placeholder for every verb of fmt but %p, which prints an
// address.
func (Value) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, placeholder) }

// MarshalText puts the placeholder into JSON and other text formats.
func (Value) MarshalText() ([]byte, error) { return []byte(placeholder), nil }

func (v Value) plain() string {
	if v.text == nil {
		return ""
	}

	return *v.text
}
