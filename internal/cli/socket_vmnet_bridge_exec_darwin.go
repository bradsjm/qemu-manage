//go:build darwin

package cli

import (
	"os"

	"golang.org/x/sys/unix"
)

func execSocketVMNetBridge(path string, argv []string) error {
	return unix.Exec(path, argv, os.Environ())
}
