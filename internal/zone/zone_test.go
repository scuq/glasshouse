package zone

import (
	"net/netip"
	"testing"
)

func TestClassOf(t *testing.T) {
	cases := map[string]Class{
		"0.0.0.0":                 Any,
		"::":                      Any,
		"127.0.0.1":               Loopback,
		"127.0.0.53":              Loopback,
		"::1":                     Loopback,
		"::ffff:127.0.0.1":        Loopback,
		"10.1.2.3":                Private,
		"172.16.0.1":              Private,
		"192.168.1.1":             Private,
		"169.254.169.254":         Private,
		"100.64.0.1":              Private,
		"fd00::1":                 Private,
		"fe80::1":                 Private,
		"fec0::5054:ff:fe12:3456": Private,
		"::ffff:10.0.0.1":         Private,
		"192.0.2.1":               Public,
		"2001:db8::1":             Public,
		"::ffff:192.0.2.1":        Public,
	}
	for s, want := range cases {
		if got := ClassOf(netip.MustParseAddr(s)); got != want {
			t.Errorf("ClassOf(%s) = %s, want %s", s, got, want)
		}
	}
}

func TestDefault(t *testing.T) {
	cases := []struct {
		z      Zone
		c      Class
		bind   bool
		permit bool
	}{
		{Edge, Private, false, true},
		{System, Private, false, true},
		{User, Public, false, true},
		{User, Loopback, false, true},
		{User, Private, false, false},
		{App, Public, false, false},
		{App, Loopback, false, false},
		{App, Public, true, true},
		{Zone("other"), Public, false, false},
	}
	for _, c := range cases {
		d := Default(c.z, c.c, c.bind)
		if d.Permit != c.permit || d.Reason == "" {
			t.Errorf("Default(%s, %s, bind %v) = %+v, want permit %v", c.z, c.c, c.bind, d, c.permit)
		}
	}
}
