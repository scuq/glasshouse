// SPDX-License-Identifier: (MIT OR GPL-2.0-only)
//
// hub.bpf.c holds the eBPF programs of glasshouse-hub (F005, ADR-006, ADR-007).
//
// The hub attaches each program one time, at the root of the cgroup tree, thus
// each socket call of each program on the machine passes through it. In the
// mode observe, each program permits each call and reports it. A report for
// the same cgroup, hook, address, and port comes at most one time in
// REPORT_NS: a QUIC server calls sendmsg for each datagram.

#include <linux/bpf.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>

char LICENSE[] SEC("license") = "Dual MIT/GPL";

// The cgroup levels below the root that each event carries. systemd puts an
// app at level 5: user.slice/user-UID.slice/user@UID.service/app.slice/X.scope.
// A container of podman is at level 5 or 6.
#define LEVELS 6

#define REPORT_NS (10ULL * 1000000000ULL)

enum hook {
	HOOK_CONNECT4 = 1,
	HOOK_CONNECT6 = 2,
	HOOK_SENDMSG4 = 3,
	HOOK_SENDMSG6 = 4,
	HOOK_BIND4 = 5,
	HOOK_BIND6 = 6,
};

// event is one report to the hub. The Go type comes from this struct.
struct event {
	__u64 time_ns;
	__u64 cgroup;
	__u64 ancestors[LEVELS];
	__u64 count;
	__u32 pid;
	__u32 uid;
	__u32 addr[4];
	__u16 port;
	__u8 hook;
	__u8 family;
	__u8 type;
	__u8 protocol;
	__u8 pad[2];
	char comm[16];
};

struct key {
	__u64 cgroup;
	__u32 addr[4];
	__u16 port;
	__u8 hook;
	__u8 protocol;
};

struct seen {
	__u64 last_ns;
	__u64 count;
};

// The counters in stats.
enum stat {
	STAT_CALLS = 0,
	STAT_EVENTS = 1,
	STAT_DROPPED = 2,
	STAT_MAX = 3,
};

struct {
	__uint(type, BPF_MAP_TYPE_RINGBUF);
	__uint(max_entries, 1 << 20);
	__uint(pinning, LIBBPF_PIN_BY_NAME);
} events SEC(".maps");

struct {
	__uint(type, BPF_MAP_TYPE_LRU_HASH);
	__uint(max_entries, 65536);
	__type(key, struct key);
	__type(value, struct seen);
	__uint(pinning, LIBBPF_PIN_BY_NAME);
} recent SEC(".maps");

struct {
	__uint(type, BPF_MAP_TYPE_PERCPU_ARRAY);
	__uint(max_entries, STAT_MAX);
	__type(key, __u32);
	__type(value, __u64);
	__uint(pinning, LIBBPF_PIN_BY_NAME);
} stats SEC(".maps");

// Force the type of struct event into the BTF of the object for bpf2go.
const struct event *unused_event __attribute__((unused));

static __always_inline void count(__u32 which)
{
	__u64 *v = bpf_map_lookup_elem(&stats, &which);
	if (v)
		(*v)++;
}

// report sends one event if the key was not reported in the last REPORT_NS.
static __always_inline int report(struct bpf_sock_addr *ctx, __u8 hook, __u32 a0,
				  __u32 a1, __u32 a2, __u32 a3)
{
	struct key k = {};
	struct seen *s;
	struct event *e;
	__u64 now = bpf_ktime_get_ns();
	__u64 n = 1;
	__u64 pid_tgid;
	int i;

	count(STAT_CALLS);
	k.cgroup = bpf_get_current_cgroup_id();
	k.addr[0] = a0;
	k.addr[1] = a1;
	k.addr[2] = a2;
	k.addr[3] = a3;
	k.port = bpf_ntohs((__u16)ctx->user_port);
	k.hook = hook;
	k.protocol = (__u8)ctx->protocol;

	s = bpf_map_lookup_elem(&recent, &k);
	if (s) {
		__sync_fetch_and_add(&s->count, 1);
		if (now - s->last_ns < REPORT_NS)
			return 1;
		// A second CPU can pass here at the same time. Then the hub gets
		// two events, which is harmless.
		n = s->count;
		s->last_ns = now;
		s->count = 0;
	} else {
		struct seen fresh = { .last_ns = now, .count = 0 };
		bpf_map_update_elem(&recent, &k, &fresh, BPF_ANY);
	}

	e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
	if (!e) {
		count(STAT_DROPPED);
		return 1;
	}
	e->time_ns = now;
	e->cgroup = k.cgroup;
	for (i = 0; i < LEVELS; i++)
		e->ancestors[i] = bpf_get_current_ancestor_cgroup_id(i + 1);
	e->count = n;
	pid_tgid = bpf_get_current_pid_tgid();
	e->pid = pid_tgid >> 32;
	e->uid = (__u32)bpf_get_current_uid_gid();
	e->addr[0] = a0;
	e->addr[1] = a1;
	e->addr[2] = a2;
	e->addr[3] = a3;
	e->port = k.port;
	e->hook = hook;
	e->family = (__u8)ctx->user_family;
	e->type = (__u8)ctx->type;
	e->protocol = k.protocol;
	e->pad[0] = 0;
	e->pad[1] = 0;
	bpf_get_current_comm(e->comm, sizeof(e->comm));
	bpf_ringbuf_submit(e, 0);
	count(STAT_EVENTS);
	return 1;
}

// Each program returns 1, which permits the call (mode observe).

SEC("cgroup/connect4")
int connect4(struct bpf_sock_addr *ctx)
{
	return report(ctx, HOOK_CONNECT4, ctx->user_ip4, 0, 0, 0);
}

SEC("cgroup/connect6")
int connect6(struct bpf_sock_addr *ctx)
{
	return report(ctx, HOOK_CONNECT6, ctx->user_ip6[0], ctx->user_ip6[1],
		      ctx->user_ip6[2], ctx->user_ip6[3]);
}

SEC("cgroup/sendmsg4")
int sendmsg4(struct bpf_sock_addr *ctx)
{
	return report(ctx, HOOK_SENDMSG4, ctx->user_ip4, 0, 0, 0);
}

SEC("cgroup/sendmsg6")
int sendmsg6(struct bpf_sock_addr *ctx)
{
	return report(ctx, HOOK_SENDMSG6, ctx->user_ip6[0], ctx->user_ip6[1],
		      ctx->user_ip6[2], ctx->user_ip6[3]);
}

SEC("cgroup/bind4")
int bind4(struct bpf_sock_addr *ctx)
{
	return report(ctx, HOOK_BIND4, ctx->user_ip4, 0, 0, 0);
}

SEC("cgroup/bind6")
int bind6(struct bpf_sock_addr *ctx)
{
	return report(ctx, HOOK_BIND6, ctx->user_ip6[0], ctx->user_ip6[1],
		      ctx->user_ip6[2], ctx->user_ip6[3]);
}
