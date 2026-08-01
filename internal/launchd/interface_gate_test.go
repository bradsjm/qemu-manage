package launchd

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestWaitForSocketVMNetInterfaceWithInspectorReady(t *testing.T) {
	calls := 0
	err := waitForSocketVMNetInterfaceWithInspector(context.Background(), "en0", func(name string) (socketVMNetInterfaceState, error) {
		calls++
		return socketVMNetInterfaceState{Name: name, Exists: true, Up: true, Running: true, Active: true}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("inspections=%d, want 1", calls)
	}
}

func TestWaitForSocketVMNetInterfaceWithInspectorReportsLatestError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	inspectionErr := errors.New("native media query failed")
	err := waitForSocketVMNetInterfaceWithInspector(ctx, "vlan0", func(string) (socketVMNetInterfaceState, error) {
		return socketVMNetInterfaceState{
			Name:       "vlan0",
			Exists:     true,
			Up:         true,
			Running:    false,
			Active:     false,
			VLAN:       true,
			VLANParent: "en0",
			VLANTag:    42,
		}, inspectionErr
	})
	if !errors.Is(err, inspectionErr) {
		t.Fatalf("error=%v, does not preserve inspection error", err)
	}
	for _, want := range []string{
		"socket_vmnet:",
		`interface "vlan0"`,
		"UP=true",
		"RUNNING=false",
		"active=false",
		`vlan parent="en0"`,
		"vlan tag=42",
		"after 0s",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error=%q, missing %q", err, want)
		}
	}
}

func TestSocketVMNetInterfaceVLANRequiresParentAndTag(t *testing.T) {
	state := socketVMNetInterfaceState{Exists: true, Up: true, Running: true, Active: true, VLAN: true}
	if socketVMNetInterfaceIsReady(state) {
		t.Fatal("VLAN without parent and tag reported ready")
	}
}
