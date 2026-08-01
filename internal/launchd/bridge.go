package launchd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"text/template"
	"time"

	"github.com/bradsjm/qemu-manage/internal/model"
)

const (
	socketVMNetInstallRootDefault = "/opt/socket_vmnet"
	socketVMNetRunRootDefault     = "/var/run"
	socketVMNetLogRoot            = "/var/log/qemu-manage"
	socketVMNetSocketGroup        = "staff"

	bridgeSocketConnectTimeout = 5 * time.Second
	bridgeSocketProbeInterval  = 100 * time.Millisecond
)

var socketVMNetBridgePlistTemplate = template.Must(template.New("socket_vmnet_bridge").Funcs(template.FuncMap{
	"xml": escapeXML,
}).Parse(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
	<dict>
		<key>Label</key>
		<string>{{xml .Label}}</string>
		<key>Program</key>
		<string>{{xml .ProgramPath}}</string>
		<key>ProgramArguments</key>
		<array>
			<string>{{xml .ProgramPath}}</string>
			<string>socket-vmnet-bridge</string>
			<string>--interface={{xml .Interface}}</string>
			<string>--daemon={{xml .DaemonPath}}</string>
			<string>--socket={{xml .SocketPath}}</string>
		</array>
		<key>RunAtLoad</key>
		<true />
		<key>KeepAlive</key>
		<true />
		<key>StandardOutPath</key>
		<string>{{xml .LogPath}}</string>
		<key>StandardErrorPath</key>
		<string>{{xml .LogPath}}</string>
		<key>ThrottleInterval</key>
		<integer>10</integer>
		<key>UserName</key>
		<string>root</string>
		<key>ProcessType</key>
		<string>Interactive</string>
	</dict>
</plist>
`))

// socketVMNetBridgePlistData holds the template fields for one bridged
// socket_vmnet LaunchDaemon plist
type socketVMNetBridgePlistData struct {
	Label       string
	ProgramPath string
	DaemonPath  string
	Interface   string
	SocketPath  string
	LogPath     string
}

// ProvisionSocketVMNetBridge hardens a Homebrew socket_vmnet installation into
// a root-owned bridged launchd service while keeping QEMU itself unprivileged.
func (m *Manager) ProvisionSocketVMNetBridge(ctx context.Context, sourceClientPath, interfaceName string) (*model.SocketVMNetConfig, error) {
	if m == nil {
		return nil, errors.New("socket_vmnet: manager is nil")
	}
	if interfaceName == "shared" {
		return nil, errors.New("socket_vmnet: shared interface does not use bridged provisioning")
	}
	if !validSocketVMNetInterface(interfaceName) {
		return nil, fmt.Errorf("socket_vmnet: invalid bridged interface %q", interfaceName)
	}

	sourceClientPath, err := validateSocketVMNetExecutable(sourceClientPath, "client")
	if err != nil {
		return nil, err
	}
	sourceDaemonPath, err := resolveSocketVMNetDaemon(sourceClientPath)
	if err != nil {
		return nil, err
	}

	config := &model.SocketVMNetConfig{
		ClientPath: m.socketVMNetClientPath(),
		SocketPath: m.socketVMNetBridgeSocketPath(interfaceName),
		Interface:  interfaceName,
	}
	wrapperPath, err := validateSocketVMNetExecutable(m.Executable, "qemu-manage")
	if err != nil {
		return nil, err
	}
	if _, err := m.inspectSocketVMNetBridgePlist(m.socketVMNetBridgePlistPath(interfaceName)); err != nil {
		return nil, err
	}
	if err := m.ensureSocketVMNetBinDir(ctx); err != nil {
		return nil, err
	}
	if err := m.installSocketVMNetBinary(ctx, sourceDaemonPath, m.socketVMNetDaemonPath()); err != nil {
		return nil, err
	}
	if err := m.installSocketVMNetBinary(ctx, sourceClientPath, config.ClientPath); err != nil {
		return nil, err
	}
	if err := m.reconcileSocketVMNetBridge(ctx, config, wrapperPath); err != nil {
		return nil, err
	}
	return config, nil
}

// EnsureSocketVMNetBridge reconciles the managed bridged service before a
// user-initiated VM start without changing the persisted VM configuration.
func (m *Manager) EnsureSocketVMNetBridge(ctx context.Context, cfg *model.SocketVMNetConfig) error {
	if cfg == nil || cfg.Interface == "shared" {
		return nil
	}
	if m == nil {
		return errors.New("socket_vmnet: manager is nil")
	}
	if !validSocketVMNetInterface(cfg.Interface) {
		return fmt.Errorf("socket_vmnet: invalid bridged interface %q", cfg.Interface)
	}
	if cfg.ClientPath != m.socketVMNetClientPath() || cfg.SocketPath != m.socketVMNetBridgeSocketPath(cfg.Interface) {
		return fmt.Errorf("socket_vmnet: bridged configuration for %q must use managed client %s and socket %s", cfg.Interface, m.socketVMNetClientPath(), m.socketVMNetBridgeSocketPath(cfg.Interface))
	}
	wrapperPath, err := validateSocketVMNetExecutable(m.Executable, "qemu-manage")
	if err != nil {
		return err
	}
	return m.reconcileSocketVMNetBridge(ctx, cfg, wrapperPath)
}

func (m *Manager) reconcileSocketVMNetBridge(ctx context.Context, config *model.SocketVMNetConfig, wrapperPath string) error {
	plistPath := m.socketVMNetBridgePlistPath(config.Interface)
	expectedPlist, err := m.renderSocketVMNetBridgePlist(config.Interface, config.SocketPath)
	if err != nil {
		return err
	}
	if _, err := m.inspectSocketVMNetBridgePlist(plistPath); err != nil {
		return err
	}
	candidate, err := writeCandidate(expectedPlist)
	if err != nil {
		return err
	}
	defer os.Remove(candidate)
	if err := m.lint(ctx, candidate); err != nil {
		return err
	}
	if err := m.installSocketVMNetBinary(ctx, wrapperPath, m.socketVMNetManagePath()); err != nil {
		return err
	}
	if err := m.ensureSocketVMNetLogDir(ctx); err != nil {
		return err
	}
	if err := m.installCandidate(ctx, domainSystem, candidate, plistPath); err != nil {
		return err
	}
	installed, verifyErr := m.inspectSocketVMNetBridgePlist(plistPath)
	if verifyErr != nil || !installed.Present || !bytes.Equal(installed.Bytes, expectedPlist) {
		if verifyErr == nil {
			verifyErr = fmt.Errorf("socket_vmnet: installed launchd plist %s differs from expected contents", plistPath)
		}
		return errors.Join(verifyErr, m.removePlist(ctx, domainSystem, plistPath))
	}
	label := socketVMNetBridgeLabel(config.Interface)
	target := "system/" + label
	loaded, err := m.printSocketVMNetBridgeLoaded(ctx, target, label)
	if err != nil {
		return err
	}
	if !loaded {
		if err := m.bootstrap(ctx, domainSystem, plistPath); err != nil {
			return err
		}
	}
	if err := m.enableSocketVMNetBridge(ctx, target); err != nil {
		return err
	}
	if err := m.kickstartSocketVMNetBridge(ctx, target); err != nil {
		return err
	}
	if err := m.waitForSocketVMNetInterface(ctx, config.Interface); err != nil {
		return err
	}
	return m.waitForSocketVMNetConnectable(ctx, config.SocketPath, config.Interface)
}

// validSocketVMNetInterface enforces the interface-name character and length rules.
func validSocketVMNetInterface(name string) bool {
	if name == "" || len(name) > 15 {
		return false
	}
	for i, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case i > 0 && (r == '-' || r == '_' || r == '.'):
		default:
			return false
		}
	}
	return true
}

// ValidSocketVMNetInterface reports whether name is valid for socket_vmnet.
func ValidSocketVMNetInterface(name string) bool {
	return validSocketVMNetInterface(name)
}

// validateSocketVMNetExecutable resolves an absolute path and verifies that it
// points to an executable regular file.
func validateSocketVMNetExecutable(path string, kind string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("socket_vmnet: %s path must be absolute", kind)
	}
	clean := filepath.Clean(path)
	info, err := os.Stat(clean)
	if err != nil {
		return "", fmt.Errorf("socket_vmnet: inspect %s %s: %w", kind, clean, err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return "", fmt.Errorf("socket_vmnet: %s %s must be an executable regular file", kind, clean)
	}
	return clean, nil
}

func resolveSocketVMNetDaemon(sourceClientPath string) (string, error) {
	candidates := []string{
		filepath.Join(filepath.Dir(sourceClientPath), "socket_vmnet"),
		"/opt/homebrew/opt/socket_vmnet/bin/socket_vmnet",
		"/usr/local/opt/socket_vmnet/bin/socket_vmnet",
	}
	var lastErr error
	for _, candidate := range candidates {
		daemonPath, err := validateSocketVMNetExecutable(candidate, "daemon")
		if err == nil {
			return daemonPath, nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("socket_vmnet: Homebrew daemon not found: %w", lastErr)
}

// socketVMNetInstallRoot returns the root-owned prefix that receives the
// installed socket_vmnet binaries
func (m *Manager) socketVMNetInstallRoot() string {
	if m != nil && m.SocketVMNetInstallRoot != "" {
		return m.SocketVMNetInstallRoot
	}
	return socketVMNetInstallRootDefault
}

// socketVMNetRunRoot returns the runtime directory that holds bridged sockets
func (m *Manager) socketVMNetRunRoot() string {
	if m != nil && m.SocketVMNetRunRoot != "" {
		return m.SocketVMNetRunRoot
	}
	return socketVMNetRunRootDefault
}

// socketVMNetSystemDir returns the LaunchDaemons directory for root-scoped bridge plists
func (m *Manager) socketVMNetSystemDir() string {
	if m != nil && m.SystemDir != "" {
		return m.SystemDir
	}
	return "/Library/LaunchDaemons"
}

// socketVMNetBridgeConnectabilityWaiter returns the socket connectability probe,
// letting tests override it.
func (m *Manager) socketVMNetBridgeConnectabilityWaiter() func(context.Context, string) error {
	if m != nil && m.WaitForSocketVMNetConnectable != nil {
		return m.WaitForSocketVMNetConnectable
	}
	return waitForSocketVMNetConnectable
}

func (m *Manager) waitForSocketVMNetInterface(ctx context.Context, interfaceName string) error {
	wait := WaitForSocketVMNetInterface
	if m != nil && m.WaitForSocketVMNetInterface != nil {
		wait = m.WaitForSocketVMNetInterface
	}
	if err := wait(ctx, interfaceName); err != nil {
		return fmt.Errorf("socket_vmnet: wait for bridged interface %s (diagnostics: %s): %w", interfaceName, m.socketVMNetBridgeLogPath(interfaceName), err)
	}
	return nil
}

// socketVMNetBinDir groups the installed socket_vmnet binaries under one prefix
func (m *Manager) socketVMNetBinDir() string {
	return filepath.Join(m.socketVMNetInstallRoot(), "bin")
}

// socketVMNetClientPath returns the managed client binary path
func (m *Manager) socketVMNetClientPath() string {
	return filepath.Join(m.socketVMNetBinDir(), "socket_vmnet_client")
}

// socketVMNetDaemonPath returns the managed daemon binary path
func (m *Manager) socketVMNetDaemonPath() string {
	return filepath.Join(m.socketVMNetBinDir(), "socket_vmnet")
}

// socketVMNetManagePath returns the managed wrapper executable path.
func (m *Manager) socketVMNetManagePath() string {
	return filepath.Join(m.socketVMNetBinDir(), "qemu-manage")
}

// socketVMNetBridgeSocketPath names the per-interface bridged socket
func (m *Manager) socketVMNetBridgeSocketPath(interfaceName string) string {
	return filepath.Join(m.socketVMNetRunRoot(), "socket_vmnet.bridged."+interfaceName)
}

// socketVMNetBridgePlistPath returns the LaunchDaemon plist path for one bridge
func (m *Manager) socketVMNetBridgePlistPath(interfaceName string) string {
	return filepath.Join(m.socketVMNetSystemDir(), socketVMNetBridgeLabel(interfaceName)+".plist")
}

// socketVMNetBridgeLogPath returns the persistent log path for one bridge.
func (m *Manager) socketVMNetBridgeLogPath(interfaceName string) string {
	return filepath.Join(socketVMNetLogRoot, "socket_vmnet.bridged."+interfaceName+".log")
}

// socketVMNetBridgeLabel builds the stable launchd label for one bridge
func socketVMNetBridgeLabel(interfaceName string) string {
	return "io.github.bradsjm.qemu-manage.socket_vmnet.bridged." + interfaceName
}

func (m *Manager) renderSocketVMNetBridgePlist(interfaceName, socketPath string) ([]byte, error) {
	var buf bytes.Buffer
	if err := socketVMNetBridgePlistTemplate.Execute(&buf, socketVMNetBridgePlistData{
		Label:       socketVMNetBridgeLabel(interfaceName),
		ProgramPath: m.socketVMNetManagePath(),
		DaemonPath:  m.socketVMNetDaemonPath(),
		Interface:   interfaceName,
		SocketPath:  socketPath,
		LogPath:     m.socketVMNetBridgeLogPath(interfaceName),
	}); err != nil {
		return nil, fmt.Errorf("socket_vmnet: render bridged launchd plist: %w", err)
	}
	return buf.Bytes(), nil
}

func inspectSocketVMNetBridgePlist(path string) (pathInspection, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return pathInspection{Path: path}, nil
	}
	if err != nil {
		return pathInspection{Path: path}, fmt.Errorf("socket_vmnet: inspect %s: %w", path, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return pathInspection{Path: path}, fmt.Errorf("socket_vmnet: stat %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return pathInspection{Path: path}, fmt.Errorf("socket_vmnet: %s is not a regular file", path)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return pathInspection{Path: path}, fmt.Errorf("socket_vmnet: cannot inspect ownership of %s", path)
	}
	if stat.Uid != 0 || stat.Gid != 0 || info.Mode().Perm() != 0644 {
		return pathInspection{Path: path, Present: true}, fmt.Errorf("socket_vmnet: launchd plist %s must be root:wheel with mode 0644", path)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return pathInspection{Path: path}, fmt.Errorf("socket_vmnet: read %s: %w", path, err)
	}
	return pathInspection{Path: path, Present: true, Bytes: data}, nil
}

func (m *Manager) inspectSocketVMNetBridgePlist(path string) (pathInspection, error) {
	if m != nil && m.InspectSocketVMNetBridgePlist != nil {
		return m.InspectSocketVMNetBridgePlist(path)
	}
	return inspectSocketVMNetBridgePlist(path)
}

func (m *Manager) ensureSocketVMNetBinDir(ctx context.Context) error {
	output, err := m.runner().Run(ctx, true, "/usr/bin/install", "-d", "-o", "root", "-g", "wheel", "-m", "0755", m.socketVMNetBinDir())
	if err != nil {
		return socketVMNetCommandError("install "+m.socketVMNetBinDir(), output, err)
	}
	return nil
}

func (m *Manager) ensureSocketVMNetLogDir(ctx context.Context) error {
	output, err := m.runner().Run(ctx, true, "/usr/bin/install", "-d", "-o", "root", "-g", "wheel", "-m", "0755", socketVMNetLogRoot)
	if err != nil {
		return socketVMNetCommandError("install "+socketVMNetLogRoot, output, err)
	}
	return nil
}

func (m *Manager) installSocketVMNetBinary(ctx context.Context, source, destination string) error {
	if filepath.Clean(source) == filepath.Clean(destination) {
		return nil
	}
	output, err := m.runner().Run(ctx, true, "/usr/bin/install", "-o", "root", "-g", "wheel", "-m", "0755", source, destination)
	if err != nil {
		return socketVMNetCommandError("install "+destination, output, err)
	}
	return nil
}

func (m *Manager) printSocketVMNetBridgeLoaded(ctx context.Context, target, label string) (bool, error) {
	output, err := m.runner().Run(ctx, false, launchctlPath, "print", target)
	if err == nil {
		return true, nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return false, commandError("print "+target, output, ctxErr)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false, commandError("print "+target, output, err)
	}
	if serviceNotFound(output, err, label) {
		return false, nil
	}
	return false, commandError("print "+target, output, err)
}

func (m *Manager) enableSocketVMNetBridge(ctx context.Context, target string) error {
	output, err := m.runner().Run(ctx, true, launchctlPath, "enable", target)
	if err != nil {
		return commandError("enable "+target, output, err)
	}
	return nil
}

func (m *Manager) kickstartSocketVMNetBridge(ctx context.Context, target string) error {
	output, err := m.runner().Run(ctx, true, launchctlPath, "kickstart", "-kp", target)
	if err != nil {
		return commandError("kickstart "+target, output, err)
	}
	return nil
}

func (m *Manager) waitForSocketVMNetConnectable(ctx context.Context, socketPath, interfaceName string) error {
	connectCtx, cancel := context.WithTimeout(ctx, bridgeSocketConnectTimeout)
	defer cancel()
	if err := m.socketVMNetBridgeConnectabilityWaiter()(connectCtx, socketPath); err != nil {
		return fmt.Errorf("socket_vmnet: wait for bridged socket %s to become connectable (diagnostics: %s): %w", socketPath, m.socketVMNetBridgeLogPath(interfaceName), err)
	}
	return nil
}

func waitForSocketVMNetConnectable(ctx context.Context, socketPath string) error {
	dialer := net.Dialer{}
	ticker := time.NewTicker(bridgeSocketProbeInterval)
	defer ticker.Stop()
	var lastErr error
	for {
		conn, err := dialer.DialContext(ctx, "unix", socketPath)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			if lastErr == nil {
				lastErr = ctx.Err()
			}
			return fmt.Errorf("%s is not connectable: %w", socketPath, lastErr)
		case <-ticker.C:
		}
	}
}

func socketVMNetCommandError(action string, output []byte, err error) error {
	text := bytes.TrimSpace(output)
	if len(text) == 0 {
		return fmt.Errorf("socket_vmnet: %s: %w", action, err)
	}
	return fmt.Errorf("socket_vmnet: %s: %w: %s", action, err, text)
}
