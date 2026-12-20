// Package zone gives the zones and the target classes of docs/security.md,
// and the decision that the mode enforce gives before a global policy exists
// (F005, ADR-007).
package zone

import "net/netip"

// Zone is the zone of a subject.
type Zone string

// The zones of docs/security.md.
const (
	Edge   Zone = "edge"
	System Zone = "system"
	User   Zone = "user"
	App    Zone = "app"
)

// Class is the class of a target address.
type Class string

// The target classes. The bind record of F009 splits loopback into
// loopback-own and loopback-other. Until then, a loopback target is Loopback.
const (
	Loopback Class = "loopback"
	Private  Class = "private"
	Public   Class = "public"
	// Any is the unspecified address, for example a bind to 0.0.0.0.
	Any Class = "any"
)

// ClassOf gives the class of an address. An IPv4 address in IPv6, such as
// ::ffff:192.0.2.1, has the class of the IPv4 address.
func ClassOf(a netip.Addr) Class {
	a = a.Unmap()
	switch {
	case a.IsUnspecified():
		return Any
	case a.IsLoopback():
		return Loopback
	case a.IsPrivate(), a.IsLinkLocalUnicast(), a.IsLinkLocalMulticast(),
		a.IsInterfaceLocalMulticast(), isShared(a):
		return Private
	}
	return Public
}

// notPublic holds the ranges that netip does not call private: the shared
// address space of RFC 6598, which carrier NAT and overlay networks use, and
// the old IPv6 site-local range, which QEMU still gives.
var notPublic = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("fec0::/10"),
}

func isShared(a netip.Addr) bool {
	for _, p := range notPublic {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// Decision is the result of a check.
type Decision struct {
	Permit bool
	Reason string
}

// Default gives the decision of the mode enforce for a connection of a
// subject in z to a target of class c, with the default rules of
// docs/security.md and no grant. A bind is not an egress, thus it is
// permitted. F010 checks the bind address.
func Default(z Zone, c Class, bind bool) Decision {
	if bind {
		return Decision{true, "a bind is not an egress"}
	}
	switch z {
	case Edge:
		return Decision{true, "the zone edge reaches what its service needs"}
	case System:
		return Decision{true, "the zone system is open at the start"}
	case User:
		switch c {
		case Public:
			return Decision{true, "the zone user reaches public addresses"}
		case Loopback:
			return Decision{true, "loopback: the owner check comes with F009"}
		case Any:
			return Decision{true, "the unspecified address"}
		}
		return Decision{false, "the zone user has no rule for private addresses"}
	case App:
		if c == Loopback {
			return Decision{false, "the zone app has no grant for loopback"}
		}
		return Decision{false, "the zone app has no egress without a grant"}
	}
	return Decision{false, "unknown zone"}
}
