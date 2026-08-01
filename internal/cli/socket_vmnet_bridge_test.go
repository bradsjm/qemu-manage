package cli

import (
	"strings"
	"testing"
)

func TestSocketVMNetBridgeDispatchesBeforeRootRefusal(t *testing.T) {
	a := testApp(t)
	a.Geteuid = func() int { return 0 }

	code, stdout, stderr := runCLI(a, "socket-vmnet-bridge")
	if code != 1 || stdout != "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "socket_vmnet:") || strings.Contains(stderr, "must not run as root") {
		t.Fatalf("stderr=%q", stderr)
	}
}

func TestSocketVMNetBridgeRejectsInvalidArguments(t *testing.T) {
	a := testApp(t)
	for _, args := range [][]string{
		{"socket-vmnet-bridge", "--interface", "en0", "--daemon", "/daemon", "--socket", "/socket", "extra"},
		{"socket-vmnet-bridge", "--interface", "bad/name", "--daemon", "/daemon", "--socket", "/socket"},
		{"socket-vmnet-bridge", "--interface", "en0", "--daemon", "daemon", "--socket", "/socket"},
		{"socket-vmnet-bridge", "--interface", "en0", "--daemon", "/daemon", "--socket", "socket"},
		{"socket-vmnet-bridge", "--interface", "en0", "--daemon", "/daemon", "--socket", "/socket", "--socket", "/other"},
	} {
		code, stdout, stderr := runCLI(a, args...)
		if code != 1 || stdout != "" || !strings.Contains(stderr, "socket_vmnet:") {
			t.Errorf("args=%q code=%d stdout=%q stderr=%q", args, code, stdout, stderr)
		}
	}
}

func TestSocketVMNetBridgeIsAbsentFromHelp(t *testing.T) {
	a := testApp(t)
	code, stdout, stderr := runCLI(a, "--help")
	if code != 0 || stderr != "" || strings.Contains(stdout, "socket-vmnet-bridge") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}
