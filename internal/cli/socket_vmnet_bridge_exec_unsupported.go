//go:build !darwin

package cli

import "fmt"

func execSocketVMNetBridge(_ string, _ []string) error {
	return fmt.Errorf("socket_vmnet: bridge daemon exec is unsupported on this platform")
}
