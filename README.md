<div align="center">

# qemu-manage

**Run headless AArch64 QEMU virtual machines on Apple Silicon from the command line.**

[![Latest release](https://img.shields.io/github/v/release/bradsjm/qemu-manage?color=096954)](https://github.com/bradsjm/qemu-manage/releases/latest)
[![CI status](https://img.shields.io/github/actions/workflow/status/bradsjm/qemu-manage/ci.yml?branch=main&label=CI&color=096954)](https://github.com/bradsjm/qemu-manage/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/bradsjm/qemu-manage?color=096954)](LICENSE)
[![Documentation](https://img.shields.io/badge/docs-GitHub%20Pages-096954)](https://bradsjm.github.io/qemu-manage/)

[Installation](#installation) · [Quick Start](#quick-start) · [VM Commands](#vm-commands) ·
[Networking](#networking) · [Autostart](#autostart) · [Security](#storage-and-security)

<img src="docs/status.svg" width="760" alt="qemu-manage status home-assistant shows a running VM with no restart required and no error.">

</div>

## Installation

On an **Apple Silicon Mac with macOS 13 or newer**, install the prebuilt binary and QEMU with Homebrew:

```sh
brew install bradsjm/tap/qemu-manage
qemu-manage doctor
```

`doctor` checks for QEMU and matching firmware. Only AArch64 guests are supported.
QEMU uses macOS Hypervisor.framework (HVF) for hardware acceleration.

<details>
<summary>Install a GitHub release, install with Go, or build from source</summary>

For these methods, install [QEMU](https://formulae.brew.sh/formula/qemu) separately with `brew install qemu`.
You need `qemu-system-aarch64` and `qemu-img`. Go installs and source builds also require Go 1.25 or newer.

### GitHub Release

Download the latest archive from [GitHub Releases](https://github.com/bradsjm/qemu-manage/releases/latest).
Archives are unsigned and target Apple Silicon only.
macOS may ask you to approve the binary in Privacy & Security.

Replace the version below with the version you want to install:

```sh
VERSION=0.7.3 # x-release-please-version
curl -fLO "https://github.com/bradsjm/qemu-manage/releases/download/v${VERSION}/qemu-manage_${VERSION}_darwin_arm64.tar.gz"
curl -fLO "https://github.com/bradsjm/qemu-manage/releases/download/v${VERSION}/checksums.txt"
shasum -a 256 -c checksums.txt
tar -xzf "qemu-manage_${VERSION}_darwin_arm64.tar.gz"
mkdir -p "$HOME/.local/bin"
install -m 0755 qemu-manage "$HOME/.local/bin/qemu-manage"
```

Make sure `$HOME/.local/bin` is on your `PATH`.

### Install with Go

Choose one of these commands to build locally:

```sh
# Latest release
go install github.com/bradsjm/qemu-manage/cmd/qemu-manage@latest

# Specific version
go install github.com/bradsjm/qemu-manage/cmd/qemu-manage@v0.7.3 # x-release-please-version
```

### Build from Source

From the repository root:

```sh
go build -o qemu-manage ./cmd/qemu-manage
./qemu-manage --help
./qemu-manage --version
```

Copy the resulting binary to a directory on your `PATH` to make it globally available.

`--version` reports the release version, VCS revision and commit time, whether the
source tree was modified, the Go toolchain version, and the project repository.

</details>

<details>
<summary>Optional networking, folder sharing, and AI agent tools</summary>

- For shared or bridged networking, install [`socket_vmnet`](https://github.com/lima-vm/socket_vmnet)
  with `brew install socket_vmnet`. See [Networking](#networking) for service setup.
- For a host folder share on a user network, install [Samba](https://formulae.brew.sh/formula/samba)
  with `brew install samba`. See [Share a Host Folder](#share-a-host-folder).
- For AI coding agents, install the [project skill](skills/). It covers commands, configuration,
  architecture, workflows, and troubleshooting:

```sh
npx skills add bradsjm/qemu-manage/skills
```

</details>

## Quick Start

Download Home Assistant OS and start it in a VM. This example forwards port 8123 on your Mac to the guest.
For a local image, an installer ISO, or a blank disk, see [Creating a VM](#creating-a-vm).

```sh
qemu-manage create home-assistant \
  --image "https://github.com/home-assistant/operating-system/releases/download/18.0/haos_generic-aarch64-18.0.qcow2.xz" \
  --cpus 2 \
  --memory 4GiB \
  --disk-size 32GiB \
  --network user \
  --forward tcp:127.0.0.1:8123:8123 \
  --guest-agent on \
  --rtc-base utc \
  --restart-policy on-failure

qemu-manage start home-assistant
qemu-manage status home-assistant
```

The `running` state confirms that QEMU started. Home Assistant can take longer to start.
When it is ready, open `http://127.0.0.1:8123` on your Mac.
For LAN discovery, see the [bridged Home Assistant example](docs-site/docs/examples/home-assistant.md).

## VM Commands

| Task | Command |
| --- | --- |
| Check the VM's files and firmware | `qemu-manage doctor home-assistant` |
| Preview the QEMU command | `qemu-manage showcmd home-assistant` |
| List all VMs | `qemu-manage list` |
| Inspect one VM | `qemu-manage info home-assistant` |
| Read the current serial log | `qemu-manage log home-assistant` |
| Connect to the serial console | `qemu-manage console home-assistant` |
| Restart the VM | `qemu-manage restart home-assistant` |
| Request a graceful shutdown | `qemu-manage stop home-assistant` |

Press <kbd>Ctrl</kbd> + <kbd>]</kbd> to disconnect from the console without stopping the VM.
Run `qemu-manage COMMAND --help` for options, examples, and environment variables.

## Features

Each running VM has its own supervisor. One binary manages the VMs without a central daemon, database, or shell.

- 💾 **[Disk images](#creating-a-vm)**: Import qcow2 or raw disks, boot an ISO, or provision a cloud image with cloud-init.
- 🖥️ **[Console and VNC](#starting-and-inspecting-a-vm)**: Use a serial terminal or open a graphical guest in Screen Sharing.
- 🌐 **[Networking](#networking)**: Use built-in NAT, share a Mac folder over SMB, or bridge a VM to your LAN.
- 📊 **[Monitoring](#monitoring)**: Collect Prometheus metrics and query each VM's health and status on localhost.
- 🔧 **[QEMU tools](#monitor-and-guest-agent)**: Run monitor commands or send JSON requests to the guest agent.
- ⏱️ **[Autostart](#autostart)**: Start a VM at login or boot with launchd while QEMU runs as the VM owner.

## Creating a VM

Choose one of the following examples. Use a unique name for each VM.
The default network is QEMU user mode with a generated MAC address.
The guest agent is off, the real-time clock uses `utc`, and VNC defaults to the `en-us` keyboard layout.
The CLI pins the Arm machine type to a specific `virt-N.N` version from the selected QEMU binary.

Use `--mac MAC` to override the generated address at creation time. The value
must be a lowercase, six-byte, colon-separated hexadecimal locally administered
unicast MAC.

For HTTP(S) imports, pass a qcow2 or raw image URL to `--image` as in the [Quick Start](#quick-start).
The CLI decompresses `.xz` and `.gz` downloads as they arrive and converts the image to a managed qcow2 disk.

<details>
<summary>Import a local image</summary>

Pass a local qcow2 or raw image to `--image`. The CLI copies and converts the disk without changing the source.

```sh
qemu-manage create appliance \
  --image "$HOME/Downloads/appliance-aarch64.qcow2" \
  --mac 02:12:34:56:78:9a \
  --cpus 2 \
  --memory 4GiB \
  --disk-size 32GiB
```

</details>

<details>
<summary>Provision a cloud image with cloud-init</summary>

Create a user-data file at `$HOME/Downloads/user-data` for a cloud-init-compatible AArch64 image:

```yaml
#cloud-config
users:
  - name: operator
    groups: [adm, sudo]
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash
```

Supply it when creating the VM:

```sh
qemu-manage create cloud-vm \
  --image "$HOME/Downloads/cloud-aarch64.qcow2" \
  --cloud-init-user-data "$HOME/Downloads/user-data" \
  --cpus 2 \
  --memory 4GiB
```

The guest image must support cloud-init's NoCloud datasource. `qemu-manage` uses
the built-in macOS `/usr/bin/hdiutil` to copy `user-data` into
a managed read-only ISO labeled `CIDATA` and generates `meta-data` with the VM
UUID as its `instance-id`. The source file need not remain after creation. The
seed stays attached across boots until you delete the VM. Cloud-init normally
applies per-instance configuration only on the first boot.

User-data may contain secrets. Guest root can read those secrets from the
attached seed, so protect the source and provisioned guest accordingly.

</details>

<details>
<summary>Install from an ARM64 ISO with VNC</summary>

Pass a local ISO to `--iso`. The CLI creates the qcow2 disk, copies the ISO
into managed storage, and boots ISO-first. VNC is useful for graphical
installers. Set `VNC_PASSWORD` to a password of 1 to 8 UTF-8 bytes before you run this command.
See [VNC security](#storage-and-security) before you enable VNC:

```sh
qemu-manage create linux \
  --iso "$HOME/Downloads/linux-arm64.iso" \
  --cpus 4 \
  --memory 4GiB \
  --disk-size 64GiB \
  --vnc \
  --vnc-password "$VNC_PASSWORD" \
  --keyboard-layout en-gb
```

</details>

<details>
<summary>Create a blank disk and preview the launch command</summary>

Without `--image` or `--iso`, the CLI creates a blank 32 GiB qcow2 disk by default.
It has no guest operating system. The port forward below maps port 2222 on your Mac to guest port 22.

```sh
qemu-manage create my-vm \
  --cpus 2 \
  --memory 4GiB \
  --network user \
  --forward tcp:127.0.0.1:2222:22 \
  --guest-agent on \
  --rtc-base utc

qemu-manage doctor my-vm
qemu-manage showcmd my-vm
```

</details>

<details>
<summary>Attach extra drives</summary>

Repeat `--drive` to append extra virtio disks after the managed primary disk:

```text
--drive file=PATH[,if=virtio][,format=raw|qcow2][,cache=none|writeback|writethrough|directsync|unsafe][,readonly=on|off]
```

Relative paths are resolved to absolute external references in the stored
configuration. Keep those files readable and in place. The CLI never copies, resizes, converts, or deletes them.
It does not change their permissions.

- If `format` is omitted, it is detected from the file header
- If `if` is omitted, it defaults to `virtio`
- All disks use QEMU threaded I/O, which is supported on macOS

```sh
qemu-manage create lab \
  --image "$HOME/Images/lab.qcow2" \
  --drive "file=disk.img,if=virtio,cache=none" \
  --drive "file=archive.qcow2,format=qcow2,readonly=on"
```

</details>

<details>
<summary>Pass USB devices through to the guest</summary>

Repeat `--usb` with either exact selector form:

```text
--usb vendor=VVVV,product=PPPP
--usb bus=N,address=N
```

Prefer vendor and product IDs. The bus and address can change when you reconnect a device.
You can select up to four USB devices without VNC. With VNC, QEMU reserves two slots for a keyboard and tablet,
so you can select only two devices.

```sh
qemu-manage create lab \
  --image "$HOME/Images/lab.qcow2" \
  --usb vendor=1d6b,product=0002 \
  --usb bus=1,address=2
```

</details>

## Networking

| Mode | Choose This When | Setup |
| --- | --- | --- |
| User (default) | You need outbound access and a few forwarded ports. | Built into QEMU. Supports [SMB](#share-a-host-folder). |
| Shared | The Mac or other VMs need direct access without port forwards. | Start the shared `socket_vmnet` service. |
| Bridged | The guest needs its own LAN address or LAN discovery. | Give `socket_vmnet` a physical or VLAN interface. |

User mode needs no privileged service. To reach a guest service from the Mac, forward a port on an explicit IPv4
address. The [Quick Start](#quick-start) does this at creation. To configure an existing VM:

```sh
qemu-manage set home-assistant \
  --network user \
  --forward tcp:127.0.0.1:8123:8123
```

<details>
<summary>Set up shared networking with socket_vmnet</summary>

The guest does not appear directly on the physical LAN.
Install the Homebrew package and start its standard shared service:

```sh
brew install socket_vmnet
sudo "$(brew --prefix)/bin/brew" services start socket_vmnet

qemu-manage create lab \
  --image "$HOME/Images/lab.qcow2" \
  --network socket_vmnet \
  --socket-vmnet-interface shared
```

During shared-network creation and explicit `set --network socket_vmnet`,
`qemu-manage` resolves `QEMU_MANAGE_SOCKET_VMNET_CLIENT` and
`QEMU_MANAGE_SOCKET_VMNET_SOCKET` first, then checks Homebrew and MacPorts
locations for each path independently. The CLI saves both absolute paths for manual starts and launchd jobs.
If `doctor` reports a writable client, see `qemu-manage set --help` for the root-owned copy procedure.

</details>

<details>
<summary>Bridge a VM to a physical or VLAN interface</summary>

Install `socket_vmnet` with `brew install socket_vmnet`, then name the macOS
host interface during creation. `qemu-manage` requests `sudo` to copy the
Homebrew daemon and client into the root-owned `/opt/socket_vmnet/bin`
directory, installs and starts one persistent bridged LaunchDaemon for that
interface, waits for its Unix socket, and stores the resulting paths in the VM
configuration:

```sh
qemu-manage create home-assistant \
  --image "$HOME/Images/haos_generic-aarch64.qcow2" \
  --network socket_vmnet \
  --socket-vmnet-interface en0
```

Manual starts and launchd jobs use the saved root-owned client and the
`/var/run/socket_vmnet.bridged.en0` socket. They do not depend on shell environment variables.
QEMU and the VM supervisor run as the VM owner. Only the networking daemon runs as root.
At boot, the VM's launchd job waits for the daemon's socket to accept connections.

At startup, the CLI checks the shared LaunchDaemon for the selected physical or VLAN interface.
The first manual bridged `start` or `restart` after the upgrade to 0.7.0 replaces and restarts the daemon.

The bridged daemon is shared by every `qemu-manage` VM using the same host
interface and remains installed when an individual VM is deleted.

</details>

> [!WARNING]
> Restarting the bridged `socket_vmnet` daemon can briefly interrupt networking for every VM on that interface.
> The VMs keep running.

### Share a Host Folder

<details>
<summary>Export one folder over SMB with user networking</summary>

Pass `--share PATH` to expose one host directory through QEMU's built-in
user-network SMB server. The option is create-only, user-network-only, and
accepts a single folder because QEMU exports exactly one fixed share named
`qemu` at `//10.0.2.4/qemu`. Relative paths are normalized to absolute. The
CLI uses the original directory in place. Keep it readable on the host.

QEMU's user-network SMB server invokes a helper at
`/opt/homebrew/sbin/samba-dot-org-smbd`, provided by the Homebrew `samba`
formula. Without this helper, `qemu-manage create NAME --share PATH` fails and
`qemu-manage doctor NAME` reports the missing `samba_smbd` prerequisite.
Install Samba before using `--share`:

```sh
brew install samba
```

Both `create` and `status` print these mount commands. Run them inside the Linux guest:

```sh
sudo mkdir -p /mnt/share
sudo mount -t cifs //10.0.2.4/qemu /mnt/share -o username=guest
```

Files written to `/mnt/share` inside the guest appear in the host directory, and
vice versa. `socket_vmnet` VMs and additional SMB folders are not supported.

</details>

## Starting and Inspecting a VM

`showcmd` prints the saved QEMU arguments without launching the VM.
It excludes one-time options such as `--boot-menu`.
For diagnostics, put the global `--debug` flag before `start`. Use `--foreground` to keep the supervisor attached:

```sh
qemu-manage --debug start home-assistant --foreground
```

<details>
<summary>Compare status, list, and info output</summary>

Use `list` for a high-level view of every managed VM, or `info` for one VM's
authenticated runtime and monitoring details:

```sh
qemu-manage list
qemu-manage list --json
qemu-manage info home-assistant
qemu-manage info home-assistant --json
```

The human `list` view includes `NAME`, `STATE`, `CPUS`, `MEMORY`, `NETWORK`,
`AUTOSTART`, `VNC`, `RESTART`, and `ERROR` columns. Its JSON form preserves the
status fields and adds the durable resource and lifecycle settings. Human
`status` output uses the compact four-column state view.

For a stopped VM, `info` reports that it is not running without querying
monitoring. Failed and transitional states report that live information is
unavailable without making an unverified offline claim. For a running or paused
VM, `info` reads the supervisor-owned, loopback-only `/info` and
`/status` endpoints. It accepts the responses only after validating the VM
identity, authenticated backend PID, and run start time. If monitoring is
disabled, unavailable, invalid, or belongs to another run, `info` falls back to
authenticated supervisor/config state instead of displaying partial or stale
monitoring data.

</details>

<details>
<summary>Open the boot menu or connect with VNC</summary>

Use `--boot-menu` for a single start if your firmware and console support a boot menu.
For the `linux` VM in the ISO example, use `vnc` to open macOS Screen Sharing:

```sh
qemu-manage start linux --boot-menu
qemu-manage status linux --json    # shows live VNC endpoint when enabled
qemu-manage vnc linux              # opens in Screen Sharing, password on clipboard
```

</details>

<details>
<summary>Restart with a timeout, a forced stop, or the boot menu</summary>

`restart` waits for the VM to stop fully before it starts the VM again under its supervisor.
You can combine stop and start options:

```sh
qemu-manage restart home-assistant
qemu-manage restart home-assistant --timeout 5m   # override the shutdown timeout
qemu-manage restart linux --force                  # force-kill during the stop phase
qemu-manage restart linux --boot-menu              # one-shot boot menu on the next start
```

If the VM is already stopped, the stop phase reports that and the start
proceeds. A stop failure aborts the restart before the start is attempted.

</details>

## Monitoring

Enable the per-VM HTTP server with `--metrics-port PORT` at creation or change the setting later:

```sh
qemu-manage set home-assistant --metrics-port 9101
```

Use `--metrics-port off` to disable it. Changes take effect on the next start.
The server runs with the VM's supervisor and listens only on `127.0.0.1`.
See the [monitoring API](API.md) for Prometheus setup, health checks, guest probes, service details, and response schemas.

> [!IMPORTANT]
> The server does not authenticate callers. Local callers can read validated guest IP addresses from `/status`.
> Other routes, including `/metrics`, omit those addresses. Add access controls before forwarding or tunneling the endpoint.

## Log Management

The supervisor creates private logs under `~/Library/Logs/qemu-manage/<NAME>/` by default.
Set `QEMU_MANAGE_LOG_ROOT` to change the parent directory.
Use `log` to print the active serial log verbatim, even when the VM is stopped:

```sh
qemu-manage log home-assistant | less
qemu-manage log home-assistant > serial.log.txt
```

<details>
<summary>Log files, rotation, and write failures</summary>

| File | Contents and Behavior |
| --- | --- |
| `serial.log` | Current guest serial output. |
| `serial.log.0` through `serial.log.2` | Older serial logs. Read these files directly. |
| `qemu.log` | QEMU process output across starts. Serial log rotation does not apply. |
| `supervisor.stdout.log` | Standard output produced by the per-VM supervisor. |
| `supervisor.stderr.log` | Standard error produced by the per-VM supervisor. |

The supervisor rotates `serial.log` at 2 MiB and retains up to three backups of at most 2 MiB each.
It discards the oldest backup on the next rotation. If the active file already exceeds the limit at startup,
the supervisor truncates it before collecting new output.

If serial-log storage fails during a run, the supervisor reports a warning and
continues forwarding the live serial stream. It stops writing the log for that run. The VM keeps running.

</details>

> [!CAUTION]
> `qemu-manage delete NAME` removes the VM's managed logs, configuration, firmware copies, disks, and runtime files.
> It keeps the original `--image` and `--iso` files and external drives.

## Monitor and Guest Agent

Use `qemu-manage monitor --help` and `qemu-manage guest-agent --help` for full command syntax.

### Monitor

Interactive monitor mode connects your terminal directly to QEMU's human monitor:

```sh
qemu-manage monitor home-assistant
```

Enter commands at QEMU's Human Monitor Protocol (HMP) prompt.
Press <kbd>Ctrl</kbd> + <kbd>]</kbd> to disconnect without stopping the VM.

You can also run one HMP command through the QEMU Machine Protocol (QMP):

```sh
qemu-manage monitor home-assistant "info status"
```

In that one-shot form, stdout is only the returned HMP text, so it is safe to
pipe into other tools or scripts.

<details>
<summary>Common QEMU monitor commands</summary>

| Command | Use |
| --- | --- |
| `help` or `help COMMAND` | List available commands or show command-specific help |
| `info status` | Show whether the VM is running, paused, or shutting down |
| `info version` | Show the running QEMU version |
| `info cpus` | Show virtual CPU state |
| `info block` | Show attached block devices and backing files |
| `info network` | Show network devices and backends |
| `info pci` | Show the guest-visible PCI topology |
| `info qtree` | Show QEMU's device tree |
| `info snapshots` | List internal disk snapshots |
| `info registers` | Show the current virtual CPU's registers |
| `stop` / `cont` | Pause or resume virtual CPU execution |
| `system_powerdown` | Request an ACPI guest shutdown |
| `system_reset` | Immediately reset the VM |

Available HMP commands depend on the QEMU version and machine configuration.
Use `help` in the monitor to inspect the commands supported by the running VM.
Commands such as `stop`, `system_powerdown`, and `system_reset` change VM state.

</details>

### Guest Agent

Enable the agent channel before starting the VM. The guest must also run the QEMU Guest Agent (QGA).

```sh
qemu-manage set home-assistant --guest-agent on
qemu-manage start home-assistant

# Wait for the guest agent to start before you send this request.
qemu-manage guest-agent home-assistant '{"execute":"guest-ping"}'
```

Send one strict JSON request object per invocation.
Supported commands depend on the agent version and guest policy. Check `supported_commands` in the
`guest-info` response. You can pipe the output to another program because stdout contains only the compact
JSON `return` value.

<details>
<summary>Inspect the guest, run a program, or request a shutdown</summary>

```sh
# List the agent's supported commands.
qemu-manage guest-agent home-assistant '{"execute":"guest-info"}'

# Inspect the guest operating system, hostname, users, and time zone.
qemu-manage guest-agent home-assistant '{"execute":"guest-get-osinfo"}'
qemu-manage guest-agent home-assistant '{"execute":"guest-get-host-name"}'
qemu-manage guest-agent home-assistant '{"execute":"guest-get-users"}'
qemu-manage guest-agent home-assistant '{"execute":"guest-get-timezone"}'

# Inspect guest network interfaces, filesystems, and disks.
qemu-manage guest-agent home-assistant '{"execute":"guest-network-get-interfaces"}'
qemu-manage guest-agent home-assistant '{"execute":"guest-get-fsinfo"}'
qemu-manage guest-agent home-assistant '{"execute":"guest-get-disks"}'
```

To run a program inside a guest that permits `guest-exec`, first capture the
returned `pid`, then substitute it into `guest-exec-status`. With
`capture-output` enabled, completed stdout and stderr are returned as Base64:

```sh
qemu-manage guest-agent home-assistant \
  '{"execute":"guest-exec","arguments":{"path":"/usr/bin/uname","arg":["-a"],"capture-output":true}}'
qemu-manage guest-agent home-assistant \
  '{"execute":"guest-exec-status","arguments":{"pid":1234}}'
```

Guest-agent commands can also change guest state. For example:

```sh
# Ask the guest operating system to shut down or reboot.
qemu-manage guest-agent home-assistant \
  '{"execute":"guest-shutdown","arguments":{"mode":"powerdown"}}'
qemu-manage guest-agent home-assistant \
  '{"execute":"guest-shutdown","arguments":{"mode":"reboot"}}'
```

</details>

## Autostart

Choose **login** to start a VM when you sign in or **boot** to start it when macOS boots.
Enabling a job schedules future starts. Add `--start` to start the VM immediately.

```sh
# Start at login.
qemu-manage autostart enable home-assistant --scope login
qemu-manage autostart status home-assistant
```

For a boot job instead, choose one of these commands:

```sh
# Start at the next boot.
qemu-manage autostart enable home-assistant --scope boot

# Or start now and at boot.
qemu-manage autostart enable home-assistant --scope boot --start
```

Boot jobs require `sudo` to install or remove the LaunchDaemon. QEMU runs as the VM owner.
With autostart enabled, `qemu-manage start NAME` uses the VM's launchd job.
Otherwise, it starts a detached supervisor. You do not need to run `launchctl` yourself.

<details>
<summary>Disable autostart or repair a job after a Homebrew upgrade</summary>

Stop the VM before you disable autostart. The command refuses to disable a running VM's job.
It unloads the job if necessary and removes the plist. You can omit `--scope`.

```sh
qemu-manage stop home-assistant
qemu-manage autostart disable home-assistant
```

The plist records the path you used to run `qemu-manage`, such as `/opt/homebrew/bin/qemu-manage`,
instead of a version-specific Homebrew Cellar path. If an older job points to the wrong binary after
an upgrade, run `enable` again with the original scope. It rewrites the plist and reports `Reconciled`:

```sh
brew upgrade qemu-manage
qemu-manage autostart enable home-assistant --scope boot   # rewrites the plist
qemu-manage doctor home-assistant                           # confirms it is healthy
```

</details>

## Storage and Security

| Data | Default Location |
| --- | --- |
| VM configuration and managed images | `~/Library/Application Support/qemu-manage/vms` |
| [Logs](#log-management) | `~/Library/Logs/qemu-manage` |
| Temporary control sockets and runtime metadata | `/tmp/qemu-manage-<uid>` |

The CLI writes strict, versioned JSON atomically. Only the owner can read and write `config.json` (mode `0600`).

> [!WARNING]
> VNC passwords are stored in plaintext in `config.json`. The command `qemu-manage config show NAME` prints the password.
> VNC traffic is unencrypted. Binding to an address other than loopback exposes VNC to the network.

<details>
<summary>Inspect, validate, and apply a configuration</summary>

- `qemu-manage config show NAME` prints the full configuration.
- `qemu-manage config validate FILE` checks a JSON file without changing the VM.
- `qemu-manage config apply NAME FILE` validates and replaces the editable configuration.

Generated files start with a `$schema` reference to
[`schema.json`](https://raw.githubusercontent.com/bradsjm/qemu-manage/main/schema.json)
for compatible editors. Use `config validate` for the full check. JSON Schema cannot enforce all rules
across fields and list items.

</details>

<details>
<summary>Override storage directories and socket_vmnet paths</summary>

- `QEMU_MANAGE_DATA_ROOT`: Override the VM data root with an absolute,
  owner-controlled directory.
- `QEMU_MANAGE_RUNTIME_ROOT`: Override the runtime root with an absolute,
  owner-controlled directory. Keep it short enough for macOS Unix-socket path
  limits.
- `QEMU_MANAGE_LOG_ROOT`: Override the log root with an absolute,
  owner-controlled directory.
- `QEMU_MANAGE_SOCKET_VMNET_CLIENT`: Override the `socket_vmnet_client`
  executable path used during explicit `socket_vmnet` resolution.
- `QEMU_MANAGE_SOCKET_VMNET_SOCKET`: Override the `socket_vmnet` daemon socket
  path used during explicit `socket_vmnet` resolution.

Autostart jobs preserve explicit roots and persisted `socket_vmnet` paths
because launchd does not inherit your shell environment.

</details>

## How It Works

The JSON configuration describes the VM you want. The supervisor reads live state from QEMU.
For a manual start without autostart, the CLI runs the same binary again in hidden `supervise` mode.
A launchd job uses the same supervisor path.

Each supervisor owns one unprivileged QEMU child, an immutable-ID lifetime lock, runtime metadata,
and a Unix control socket that authenticates peers. Supervisors run independently.

<details>
<summary>Follow a command from the CLI to QEMU</summary>

```mermaid
%%{init: {"theme":"base","themeVariables":{"primaryColor":"#e3f6ef","primaryTextColor":"#102923","primaryBorderColor":"#096954","lineColor":"#728698","secondaryColor":"#e3f0ff","tertiaryColor":"#f0f4fa","edgeLabelBackground":"#f0f4fa","textColor":"#102923"}}}%%
flowchart TD
    User["User"] --> Binary["cmd/qemu-manage"]
    Binary --> CLI["internal/cli"]
    CLI --> Config["internal/model + internal/store<br/>Configuration, files, locks"]
    CLI --> Lifecycle["internal/lifecycle + internal/console<br/>Status, stop, serial console"]
    CLI -->|Manual start| Supervisor["internal/supervisor<br/>One per running VM"]
    Launchd["launchd job"] --> Supervisor
    Lifecycle -->|Authenticated Unix socket| Supervisor
    Supervisor --> Backend["internal/backend + internal/qemu<br/>Arguments, QMP, optional QGA"]
    Supervisor --> Runtime["Runtime metadata, control socket,<br/>lifetime lock"]
    Supervisor --> Monitoring["internal/monitoring"]
    Backend -->|QMP, QGA, process data| Monitoring
    Backend --> QEMU["Unprivileged QEMU child"]
    Monitoring --> HTTP["Optional loopback HTTP<br/>Prometheus metrics and JSON"]
```

</details>

## Development

See the [documentation site](https://bradsjm.github.io/qemu-manage/) and [changelog](CHANGELOG.md).
Follow the [contribution guide](CONTRIBUTING.md) for local checks and the [security policy](SECURITY.md)
to report a vulnerability.

Development used the [Oh My Pi](https://omp.sh/) coding harness with GPT 5.6.
You can also [ask DeepWiki about the code](https://deepwiki.com/bradsjm/qemu-manage).

## License

Licensed under the [Apache License 2.0](LICENSE).

[↑ Back to top](#qemu-manage)
