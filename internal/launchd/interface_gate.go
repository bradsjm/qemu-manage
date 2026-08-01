package launchd

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const socketVMNetInterfacePollInterval = 100 * time.Millisecond

// socketVMNetInterfaceState is the native interface state required before a
// bridged socket_vmnet daemon can start.
type socketVMNetInterfaceState struct {
	Name       string
	Exists     bool
	Up         bool
	Running    bool
	Active     bool
	VLAN       bool
	VLANParent string
	VLANTag    uint16
}

type socketVMNetInterfaceInspector func(string) (socketVMNetInterfaceState, error)

// WaitForSocketVMNetInterface waits until name satisfies the native bridged-interface gate.
func WaitForSocketVMNetInterface(ctx context.Context, name string) error {
	return waitForSocketVMNetInterface(ctx, name)
}

func waitForSocketVMNetInterface(ctx context.Context, name string) error {
	return waitForSocketVMNetInterfaceWithInspector(ctx, name, inspectSocketVMNetInterface)
}

func waitForSocketVMNetInterfaceWithInspector(ctx context.Context, name string, inspect socketVMNetInterfaceInspector) error {
	started := time.Now()
	ticker := time.NewTicker(socketVMNetInterfacePollInterval)
	defer ticker.Stop()

	var state socketVMNetInterfaceState
	var inspectionErr error
	for {
		state, inspectionErr = inspect(name)
		if inspectionErr == nil && socketVMNetInterfaceIsReady(state) {
			return nil
		}

		select {
		case <-ctx.Done():
			if inspectionErr != nil {
				return socketVMNetInterfaceWaitError(name, state, time.Since(started), fmt.Errorf("%w; context: %w", inspectionErr, ctx.Err()))
			}
			return socketVMNetInterfaceWaitError(name, state, time.Since(started), ctx.Err())
		case <-ticker.C:
		}
	}
}

func socketVMNetInterfaceIsReady(state socketVMNetInterfaceState) bool {
	if !state.Exists || !state.Up || !state.Running || !state.Active {
		return false
	}
	return !state.VLAN || (state.VLANParent != "" && state.VLANTag != 0)
}

func socketVMNetInterfaceWaitError(name string, state socketVMNetInterfaceState, elapsed time.Duration, cause error) error {
	interfaceName := state.Name
	if interfaceName == "" {
		interfaceName = name
	}
	vlan := ""
	if state.VLAN {
		vlan = fmt.Sprintf(", vlan parent=%q, vlan tag=%d", state.VLANParent, state.VLANTag)
	}
	return fmt.Errorf("socket_vmnet: interface %q unavailable after %s (exists=%t, UP=%t, RUNNING=%t, active=%t%s): %w", interfaceName, elapsed.Round(time.Millisecond), state.Exists, state.Up, state.Running, state.Active, vlan, cause)
}

func isSocketVMNetInterfaceMediaUnavailable(err error) bool {
	return errors.Is(err, errSocketVMNetInterfaceMediaUnavailable)
}

var errSocketVMNetInterfaceMediaUnavailable = errors.New("socket_vmnet interface media status unavailable")
