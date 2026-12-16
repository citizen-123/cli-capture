package protocol

import (
	"errors"
	"strings"
	"testing"
)

func TestGuardTurnsAPanicIntoAnError(t *testing.T) {
	err := Guard(func() error { panic("malformed traffic") })
	if err == nil || !strings.Contains(err.Error(), "malformed traffic") {
		t.Fatalf("Guard = %v, want the panic as an error", err)
	}
	sentinel := errors.New("ordinary")
	if err := Guard(func() error { return sentinel }); !errors.Is(err, sentinel) {
		t.Fatalf("Guard = %v, want the function's own error", err)
	}
}
