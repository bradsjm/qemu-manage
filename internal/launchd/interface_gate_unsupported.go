//go:build !darwin

package launchd

import "fmt"

func inspectSocketVMNetInterface(name string) (socketVMNetInterfaceState, error) {
	return socketVMNetInterfaceState{Name: name}, fmt.Errorf("socket_vmnet: interface inspection is unsupported on this platform")
}
