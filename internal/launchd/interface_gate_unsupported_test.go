//go:build !darwin

package launchd

import (
	"strings"
	"testing"
)

func TestInspectSocketVMNetInterfaceUnsupported(t *testing.T) {
	state, err := inspectSocketVMNetInterface("en0")
	if err == nil {
		t.Fatal("inspectSocketVMNetInterface error=nil")
	}
	if state.Name != "en0" || state.Exists {
		t.Fatalf("state=%+v, want named missing interface", state)
	}
	if !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("error=%q, want unsupported-platform error", err)
	}
}
