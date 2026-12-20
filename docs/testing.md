# glasshouse testing - the test machine and the checks

## BLUF

`test/vm.sh` starts a Debian test machine in QEMU, runs the install script on it, and checks the result without an operator.
It needs only podman, because QEMU runs in the development image.
With KVM, a run takes minutes. Without KVM, QEMU emulates the processor and apt is slow.
The GitHub workflow `ci` runs the test on amd64 with KVM.
Run `test/vm.sh test` before a change of the install script.

## Usage

**test/vm.sh** [**--arch** **amd64** | **arm64**] *command* [*arg*...]

## Description

The commands:

| Command | What it does |
|---|---|
| `test` | `up`, `install`, `hub`, `check`, then `down`. The exit status is 1 if a check fails |
| `up` | Starts the machine and waits for SSH |
| `install` [*arg*] | Copies `install.sh` to the machine and runs it as root with *arg* |
| `hub` | Installs the newest package of the hub from `dist/` over the package of the apt repository, if `GLASSHOUSE_LOCAL_HUB` is set |
| `check` | Runs the checks |
| `ssh` [*cmd*] | Runs *cmd* on the machine as the user `tester`, or opens a shell |
| `copy` *file* *dir* | Copies *file* to *dir* on the machine |
| `down` | Stops the machine and removes its disk |

The machine is the Debian 13 cloud image with an overlay disk of 20 GB.
cloud-init makes two users: `tester` with sudo and an SSH key, and `alice` with a password for the login checks.
SSH listens only on the loopback interface in the container of the machine.

The test sets `JAD_IMAGE=never`, because a build of the jad image takes long.
It installs no browser.

The checks:

1. farglass serves its login page on port 8443.
2. The jad gateway answers on port 7433.
3. `glasshouse-hub` runs in the mode observe.
4. `ghctl` shows the mode and the subjects of the caller.
5. A user sees only their own subjects, and an operator sees all.
6. `ghctl events` shows a connection of the caller.
7. `farglass-client` is not installed.
8. jad runs for alice with no manual `jad install`. The test turns on linger for alice, which starts her user manager as a login does.
9. A second run of `install.sh` changes nothing.

### Hyper-V

The script does not drive Hyper-V. Test a Hyper-V machine by hand:

1. Download the Debian 13 netinst image for amd64.
2. In Hyper-V Manager, make a generation 2 machine with 4 GB of memory, a disk of 30 GB, and the default switch.
3. In the security settings of the machine, keep Secure Boot on and select the template **Microsoft UEFI Certificate Authority**.
4. Install Debian without a desktop. Select **SSH server** and **standard system utilities** only.
5. Copy `install.sh` to the machine and run `sudo sh install.sh --user USER`.
6. Open `https://ADDRESS:8443` in the browser of the Windows computer, and log in as USER.
7. Run `mokutil --sb-state` on the machine. It must show `SecureBoot enabled`.

## Environment

`GLASSHOUSE_KEEP`
: If set, `test` does not stop the machine at the end.

`GLASSHOUSE_LOCAL_HUB`
: If set, `test` installs the package of the hub from `dist/`, thus the checks test a hub before its release. Run `make debs` first. The workflow `ci` sets it.

`GLASSHOUSE_WAIT_SSH`
: The time in seconds that `up` waits for SSH. The default is 900.

## Files

`~/.cache/glasshouse/debian-13-genericcloud-ARCH.qcow2`
: The cloud image, downloaded at the first run.

`~/.cache/glasshouse/vm-ARCH/`
: The disk, the SSH key, the cloud-init files, and `console.log` of the machine.

`tools/Containerfile`
: The development image with QEMU and clang.

## Examples

Test the install on the architecture of this computer:

```sh
test/vm.sh test
```

Test a local build of the hub:

```sh
make debs
GLASSHOUSE_LOCAL_HUB=1 test/vm.sh test
```

Keep the machine, then look at the journal of farglass:

```sh
GLASSHOUSE_KEEP=1 test/vm.sh test
test/vm.sh ssh 'sudo journalctl -u farglassd -n 50'
test/vm.sh down
```

## See also

- `docs/install.md`
- qemu-system-aarch64(1)
- podman-run(1)
