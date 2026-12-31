package fault_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/OPAL-vpn/opal-core/internal/domain/fault"
)

const errSample = fault.Code("sample-code")

func TestCodeSurvivesWrapping(t *testing.T) {
	err := fmt.Errorf("while doing something: %w", errSample)

	if !errors.Is(err, errSample) {
		t.Error("a wrapped code must still be recognised")
	}

	var code fault.Code
	if !errors.As(err, &code) || code != errSample {
		t.Errorf("want the code back from the error, got %q", code)
	}
	if errSample.Error() != "sample-code" {
		t.Errorf("the text of a code is the code, got %q", errSample.Error())
	}
}
