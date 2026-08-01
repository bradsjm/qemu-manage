package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/bradsjm/qemu-manage/internal/launchd"
)

const socketVMNetBridgeInterfaceWaitTimeout = 30 * time.Second

var socketVMNetBridgeExec = execSocketVMNetBridge

func (a *App) runSocketVMNetBridge(ctx context.Context, args []string, stderr io.Writer) error {
	flagCount := map[string]int{}
	for _, arg := range args {
		name, _, hasValue := strings.Cut(arg, "=")
		if hasValue || name == "--interface" || name == "--daemon" || name == "--socket" {
			flagCount[name]++
		}
	}
	if flagCount["--interface"] != 1 || flagCount["--daemon"] != 1 || flagCount["--socket"] != 1 {
		return fmt.Errorf("socket_vmnet: socket-vmnet-bridge requires exactly one --interface, --daemon, and --socket")
	}

	flags := flag.NewFlagSet("socket-vmnet-bridge", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	interfaceName := flags.String("interface", "", "")
	daemonPath := flags.String("daemon", "", "")
	socketPath := flags.String("socket", "", "")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("socket_vmnet: parse bridge arguments: %w", err)
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("socket_vmnet: socket-vmnet-bridge does not accept positional arguments")
	}
	if *interfaceName == "" || *daemonPath == "" || *socketPath == "" {
		return fmt.Errorf("socket_vmnet: socket-vmnet-bridge requires --interface, --daemon, and --socket")
	}
	if !launchd.ValidSocketVMNetInterface(*interfaceName) {
		return fmt.Errorf("socket_vmnet: invalid bridged interface %q", *interfaceName)
	}
	if !filepath.IsAbs(*daemonPath) {
		return fmt.Errorf("socket_vmnet: daemon path must be absolute: %q", *daemonPath)
	}
	if !filepath.IsAbs(*socketPath) {
		return fmt.Errorf("socket_vmnet: socket path must be absolute: %q", *socketPath)
	}

	waitCtx, cancel := context.WithTimeout(ctx, socketVMNetBridgeInterfaceWaitTimeout)
	defer cancel()
	if err := launchd.WaitForSocketVMNetInterface(waitCtx, *interfaceName); err != nil {
		fmt.Fprintf(stderr, "%v; diagnostics: /var/log/qemu-manage/socket_vmnet.bridged.%s.log\n", err, *interfaceName)
		return &silentError{err: err}
	}

	if err := socketVMNetBridgeExec(*daemonPath, []string{
		*daemonPath,
		"--socket-group=staff",
		"--vmnet-mode=bridged",
		"--vmnet-interface=" + *interfaceName,
		*socketPath,
	}); err != nil {
		return fmt.Errorf("socket_vmnet: exec bridge daemon: %w", err)
	}
	return nil
}
