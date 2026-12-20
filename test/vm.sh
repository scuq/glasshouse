#!/bin/sh
# vm.sh starts a Debian test machine in QEMU, installs glasshouse on it, and
# checks it without an operator (F002).
#
# QEMU runs in the container localhost/glasshouse-dev (tools/Containerfile),
# thus the computer needs only podman. With /dev/kvm, QEMU uses KVM. Without
# it, QEMU emulates the processor, which is slow.
#
# usage: test/vm.sh [--arch amd64|arm64] COMMAND [ARG...]
#
#   test            up, install, check, then down; exit 1 if a check fails
#   up              start the machine and wait for SSH
#   install [ARG]   copy install.sh and run it as root with ARG
#   check           run the checks of F002
#   hub             install the package of the hub from dist/, if
#                   GLASSHOUSE_LOCAL_HUB is set; the test does it after install
#   ssh [CMD]       run CMD on the machine as the user tester, or open a shell
#   copy FILE DIR   copy FILE to DIR on the machine
#   down            stop the machine and remove its disk
set -eu

here=$(cd "$(dirname "$0")" && pwd)
repo=$(dirname "$here")
arch=$(uname -m)
case $arch in
aarch64 | arm64) arch=arm64 ;;
x86_64 | amd64) arch=amd64 ;;
esac

if [ "${1:-}" = --arch ]; then
	[ $# -ge 2 ] || { echo "usage: vm.sh [--arch amd64|arm64] COMMAND" >&2; exit 2; }
	arch=$2
	shift 2
fi
case $arch in
amd64 | arm64) ;;
*) echo "vm.sh: the architecture must be amd64 or arm64" >&2; exit 2 ;;
esac

cache=${XDG_CACHE_HOME:-$HOME/.cache}/glasshouse
work=$cache/vm-$arch
image=localhost/glasshouse-dev
name=glasshouse-vm-$arch
base=$cache/debian-13-genericcloud-$arch.qcow2
base_url=https://cloud.debian.org/images/cloud/trixie/latest/debian-13-genericcloud-$arch.qcow2
# Emulation without KVM boots in minutes, and apt runs many times slower.
wait_ssh=${GLASSHOUSE_WAIT_SSH:-900}
# The password of the test user alice, for the login checks. The machine
# listens only on the loopback interface of its container.
password=glasshouse-test

say() { printf 'vm: %s\n' "$*"; }
die() { printf 'vm: %s\n' "$*" >&2; exit 1; }

# box runs a command in the container of the machine.
box() { podman exec -i "$name" "$@"; }

ssh_opts="-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR -o ConnectTimeout=10 -i /work/id -p 2222"

on() {
	# shellcheck disable=SC2086
	box ssh $ssh_opts tester@127.0.0.1 "$@"
}

need_image() {
	podman image exists "$image" || podman build -q -t "$image" "$repo/tools" >/dev/null
}

need_base() {
	[ -f "$base" ] && return 0
	mkdir -p "$cache"
	say "download $base_url"
	curl -fsSL -o "$base.part" "$base_url"
	mv "$base.part" "$base"
}

seed() {
	cat >"$work/user-data" <<EOF
#cloud-config
hostname: glasshouse-test
users:
  - name: tester
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash
    ssh_authorized_keys:
      - $(cat "$work/id.pub")
  - name: alice
    shell: /bin/bash
    lock_passwd: false
chpasswd:
  expire: false
  users:
    - name: alice
      password: $password
      type: text
package_update: false
EOF
	printf 'instance-id: glasshouse-%s\nlocal-hostname: glasshouse-test\n' "$(date +%s)" >"$work/meta-data"
}

cmd_up() {
	if podman container exists "$name"; then
		say "the machine runs already"
		return 0
	fi
	need_image
	need_base
	mkdir -p "$work"
	rm -f "$work/disk.qcow2" "$work/id" "$work/id.pub" "$work/console.log"
	ssh-keygen -q -t ed25519 -N '' -f "$work/id" -C glasshouse-test 2>/dev/null ||
		podman run --rm -v "$work:/work:z" "$image" ssh-keygen -q -t ed25519 -N '' -f /work/id -C glasshouse-test
	seed

	kvm="" accel=tcg
	if [ -w /dev/kvm ] && [ "$arch" = "$(uname -m | sed 's/aarch64/arm64/; s/x86_64/amd64/')" ]; then
		kvm="--device /dev/kvm"
		accel=kvm
	fi
	cpu=max
	[ $accel = kvm ] && cpu=host
	case $arch in
	arm64) qemu="qemu-system-aarch64 -M virt -cpu $cpu -bios /usr/share/qemu-efi-aarch64/QEMU_EFI.fd" ;;
	amd64) qemu="qemu-system-x86_64 -M q35 -cpu $cpu" ;;
	esac
	say "start the machine ($arch, $accel)"
	# shellcheck disable=SC2086
	podman run -d --rm --name "$name" $kvm -v "$work:/work:z" -v "$cache:/cache:ro,z" "$image" sh -c "
		set -e
		qemu-img create -q -f qcow2 -b /cache/$(basename "$base") -F qcow2 /work/disk.qcow2 20G
		xorriso -as mkisofs -quiet -o /work/seed.iso -V cidata -J -r /work/user-data /work/meta-data
		exec $qemu -accel $accel -smp 2 -m 3072 -nographic \
			-drive file=/work/disk.qcow2,if=virtio \
			-drive file=/work/seed.iso,if=virtio,media=cdrom \
			-netdev user,id=n0,hostfwd=tcp:127.0.0.1:2222-:22 -device virtio-net-pci,netdev=n0 \
			-serial file:/work/console.log -monitor none -display none
	" >/dev/null
	say "wait for SSH, at most $wait_ssh s"
	t=0
	while ! on true 2>/dev/null; do
		podman container exists "$name" || die "QEMU stopped. See $work/console.log"
		t=$((t + 10))
		[ $t -lt "$wait_ssh" ] || die "no SSH after $wait_ssh s. See $work/console.log"
		sleep 10
	done
	on 'cloud-init status --wait >/dev/null 2>&1 || true'
	say "the machine is up after about $t s"
}

cmd_copy() {
	[ $# -eq 2 ] || die "usage: vm.sh copy FILE DIR"
	box sh -c "cat > /tmp/copy" <"$1"
	box sh -c "scp -q $(echo "$ssh_opts" | sed 's/-p 2222/-P 2222/') /tmp/copy tester@127.0.0.1:/tmp/copy"
	on "sudo install -D -m 0755 /tmp/copy '$2/$(basename "$1")'"
}

# cmd_hub installs the package of the hub from a local build over the
# package of the apt repository, thus a test can check a hub before its release.
cmd_hub() {
	[ -n "${GLASSHOUSE_LOCAL_HUB:-}" ] || return 0
	# The build names the packages, thus ls is safe here.
	# shellcheck disable=SC2012
	deb=$(ls -t "$repo"/dist/glasshouse-hub_*_"$arch".deb 2>/dev/null | head -n 1)
	[ -n "$deb" ] || die "no package of the hub in dist/, run make debs first"
	cmd_copy "$deb" /tmp/glasshouse
	on "sudo dpkg -i /tmp/glasshouse/$(basename "$deb")"
}

cmd_install() {
	cmd_copy "$repo/install.sh" /tmp/glasshouse
	# The test builds no image of jad at the first login: that takes long.
	on "echo JAD_IMAGE=never | sudo tee /etc/default/glasshouse-jad >/dev/null"
	on "sudo sh /tmp/glasshouse/install.sh --user alice --browser none $*"
}

failed=0
pass() { printf 'PASS %s\n' "$*"; }
fail() {
	printf 'FAIL %s\n' "$*"
	failed=1
}

# The single quotes keep $(...) for the shell of the machine.
# shellcheck disable=SC2016
cmd_check() {
	failed=0
	if on 'curl -fsk https://127.0.0.1:8443/ | grep -qi farglass'; then
		pass "farglass serves its login page on port 8443"
	else
		fail "farglass serves its login page on port 8443"
	fi
	if on 'curl -sk -o /dev/null -w "%{http_code}" https://127.0.0.1:7433/ | grep -q "^[23]"'; then
		pass "the jad gateway answers on port 7433"
	else
		fail "the jad gateway answers on port 7433"
	fi
	if on 'systemctl is-active -q glasshouse-hub && sudo journalctl -u glasshouse-hub -o cat | grep -q "mode observe"'; then
		pass "glasshouse-hub runs in the mode observe"
	else
		fail "glasshouse-hub runs in the mode observe"
	fi
	if on 'ghctl status | grep -q "^mode  *observe" && ghctl subjects | grep -q " /user.slice/user-$(id -u).slice$"'; then
		pass "ghctl shows the mode and the subjects of the caller"
	else
		fail "ghctl shows the mode and the subjects of the caller"
	fi
	if on '! ghctl subjects | grep -q " /system.slice/ssh.service$" && sudo ghctl subjects | grep -q " /system.slice/ssh.service$"'; then
		pass "a user sees only their own subjects, an operator sees all"
	else
		fail "a user sees only their own subjects, an operator sees all"
	fi
	if on 'timeout 20 ghctl events > /tmp/events & sleep 2; curl -s -o /dev/null -m 3 http://192.0.2.1/ ; wait; grep -q "192.0.2.1:80" /tmp/events'; then
		pass "ghctl events shows a connection of the caller"
	else
		fail "ghctl events shows a connection of the caller"
	fi
	if on '! dpkg-query -W -f "\${db:Status-Status}" farglass-client 2>/dev/null | grep -qx installed'; then
		pass "farglass-client is not installed"
	else
		fail "farglass-client is not installed"
	fi
	# A user manager for alice starts the user units, as a login does.
	on 'sudo loginctl enable-linger alice'
	ok=false
	for _ in $(seq 1 60); do
		if on 'sudo -u alice XDG_RUNTIME_DIR=/run/user/$(id -u alice) systemctl --user is-active -q jad' 2>/dev/null; then
			ok=true
			break
		fi
		sleep 5
	done
	if $ok; then
		pass "jad runs for alice with no manual jad install"
	else
		fail "jad runs for alice with no manual jad install"
		on 'sudo -u alice XDG_RUNTIME_DIR=/run/user/$(id -u alice) systemctl --user status glasshouse-jad-setup jad --no-pager' || true
	fi
	out=$(on "sudo sh /tmp/glasshouse/install.sh --user alice --browser none" 2>&1)
	if echo "$out" | grep -v -e 'glasshouse: done' -e 'glasshouse: farglass:' -e 'glasshouse: jad:' | grep -q .; then
		fail "a second run of install.sh changes nothing"
		echo "$out"
	else
		pass "a second run of install.sh changes nothing"
	fi
	return $failed
}

cmd_down() {
	podman rm -f -t 5 "$name" >/dev/null 2>&1 || true
	rm -f "$work/disk.qcow2" "$work/seed.iso"
	say "the machine is stopped"
}

cmd_test() {
	cmd_up
	rc=0
	cmd_install || rc=1
	[ $rc -ne 0 ] || cmd_hub || rc=1
	[ $rc -ne 0 ] || cmd_check || rc=1
	[ -n "${GLASSHOUSE_KEEP:-}" ] || cmd_down
	return $rc
}

[ $# -ge 1 ] || { sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'; exit 2; }
command=$1
shift
case $command in
test) cmd_test ;;
up) cmd_up ;;
install) cmd_install "$@" ;;
hub) cmd_hub ;;
check) cmd_check ;;
ssh) on "$@" ;;
copy) cmd_copy "$@" ;;
down) cmd_down ;;
*) die "unknown command $command" ;;
esac
