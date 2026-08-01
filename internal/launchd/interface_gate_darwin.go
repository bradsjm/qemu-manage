//go:build darwin

package launchd

import (
	"errors"
	"fmt"
	"net"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	darwinIFMAVALID = 0x00000001
	darwinIFMACTIVE = 0x00000002
)

// darwinIfmediareq is a byte-exact ifmediareq ioctl buffer. Darwin's ioctl
// encoding reserves 44 bytes for this ABI structure.
type darwinIfmediareq [44]byte

type darwinVLANRequest struct {
	Parent [unix.IFNAMSIZ]byte
	Tag    uint16
}

type darwinIfreqVLAN struct {
	Name [unix.IFNAMSIZ]byte
	Data *darwinVLANRequest
	_    [8]byte
}

func inspectSocketVMNetInterface(name string) (socketVMNetInterfaceState, error) {
	state, mediaErr := inspectDarwinSocketVMNetInterface(name)
	if !state.Exists {
		return state, mediaErr
	}

	parent, tag, vlan, err := inspectDarwinSocketVMNetVLAN(name)
	if err != nil {
		return state, err
	}
	if !vlan {
		return state, mediaErr
	}

	state.VLAN = true
	state.VLANParent = parent
	state.VLANTag = tag
	if parent == "" || tag == 0 {
		return state, fmt.Errorf("socket_vmnet: VLAN interface %q returned incomplete VLAN configuration", name)
	}

	parentState, parentMediaErr := inspectDarwinSocketVMNetInterface(parent)
	if !parentState.Exists {
		if parentMediaErr != nil {
			return state, fmt.Errorf("socket_vmnet: inspect VLAN parent %q: %w", parent, parentMediaErr)
		}
		return state, fmt.Errorf("socket_vmnet: VLAN parent %q does not exist", parent)
	}
	if parentMediaErr != nil {
		return state, fmt.Errorf("socket_vmnet: inspect VLAN parent %q: %w", parent, parentMediaErr)
	}
	if isSocketVMNetInterfaceMediaUnavailable(mediaErr) {
		state.Active = parentState.Active
		mediaErr = nil
	}
	if mediaErr != nil {
		return state, mediaErr
	}
	if !parentState.Up || !parentState.Running || !parentState.Active {
		return state, fmt.Errorf("socket_vmnet: VLAN parent %q unavailable (UP=%t, RUNNING=%t, active=%t)", parent, parentState.Up, parentState.Running, parentState.Active)
	}
	return state, nil
}

func inspectDarwinSocketVMNetInterface(name string) (socketVMNetInterfaceState, error) {
	state := socketVMNetInterfaceState{Name: name}
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return state, fmt.Errorf("socket_vmnet: inspect interface %q: %w", name, err)
	}
	state.Exists = true
	state.Up = iface.Flags&net.FlagUp != 0
	state.Running = iface.Flags&net.FlagRunning != 0

	active, err := inspectDarwinSocketVMNetMedia(name)
	if err != nil {
		return state, err
	}
	state.Active = active
	return state, nil
}

func inspectDarwinSocketVMNetMedia(name string) (bool, error) {
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM, 0)
	if err != nil {
		return false, fmt.Errorf("socket_vmnet: open interface socket: %w", err)
	}
	defer unix.Close(fd)

	var request darwinIfmediareq
	copy(request[:unix.IFNAMSIZ], name)
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(unix.SIOCGIFMEDIA), uintptr(unsafe.Pointer(&request))); errno != 0 {
		if errors.Is(errno, unix.EINVAL) || errors.Is(errno, unix.ENOTTY) || errors.Is(errno, unix.EOPNOTSUPP) {
			return false, fmt.Errorf("%w: %v", errSocketVMNetInterfaceMediaUnavailable, errno)
		}
		return false, fmt.Errorf("socket_vmnet: query media for interface %q: %w", name, errno)
	}
	status := *(*uint32)(unsafe.Pointer(&request[24]))
	return status&(darwinIFMAVALID|darwinIFMACTIVE) == darwinIFMAVALID|darwinIFMACTIVE, nil
}

func inspectDarwinSocketVMNetVLAN(name string) (parent string, tag uint16, vlan bool, err error) {
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM, 0)
	if err != nil {
		return "", 0, false, fmt.Errorf("socket_vmnet: open interface socket: %w", err)
	}
	defer unix.Close(fd)

	var vlanRequest darwinVLANRequest
	var request darwinIfreqVLAN
	copy(request.Name[:], name)
	request.Data = &vlanRequest
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(unix.SIOCGETVLAN), uintptr(unsafe.Pointer(&request))); errno != 0 {
		if errors.Is(errno, unix.EINVAL) || errors.Is(errno, unix.ENOTTY) || errors.Is(errno, unix.EOPNOTSUPP) {
			return "", 0, false, nil
		}
		return "", 0, false, fmt.Errorf("socket_vmnet: query VLAN for interface %q: %w", name, errno)
	}
	return cString(vlanRequest.Parent[:]), vlanRequest.Tag, true, nil
}

func cString(value []byte) string {
	for i, b := range value {
		if b == 0 {
			return string(value[:i])
		}
	}
	return string(value)
}
