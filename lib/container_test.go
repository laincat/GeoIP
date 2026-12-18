package lib

import (
	"net/netip"
	"slices"
	"testing"
)

func TestContainerFamiliesAndSnapshots(t *testing.T) {
	entry := func(prefixes ...string) *Entry {
		t.Helper()
		e := NewEntry(" service ")
		for _, p := range prefixes {
			if err := e.AddPrefix(p); err != nil {
				t.Fatal(err)
			}
		}
		return e
	}
	c := NewContainer()
	a := entry("1.1.1.0/25", "2001:db8::/33")
	b := entry("1.1.1.128/25", "2001:db8:8000::/33")
	check := func(want ...string) {
		t.Helper()
		got, err := a.MarshalText()
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("got %v (%v), want %v", got, err, want)
		}
	}
	if err := c.Add(a); err != nil {
		t.Fatal(err)
	}
	check("1.1.1.0/25", "2001:db8::/33")
	if err := c.Add(b, IgnoreIPv4, nil, IgnoreIPv6); err != nil {
		t.Fatal(err)
	}
	check("1.1.1.0/24", "2001:db8::/33")
	if err := c.Add(b); err != nil {
		t.Fatal(err)
	}
	check("1.1.1.0/24", "2001:db8::/32")
	if err := c.Remove(b, CaseRemovePrefix, IgnoreIPv4); err != nil {
		t.Fatal(err)
	}
	check("1.1.1.0/24", "2001:db8::/33")
	if err := c.Remove(b, CaseRemovePrefix); err != nil {
		t.Fatal(err)
	}
	check("1.1.1.0/25", "2001:db8::/33")
	for query, match := range map[string]bool{"1.1.1.127": true, "1.1.1.128": false, "2001:db8::/33": true, "2001:db8::/32": false} {
		names, found, err := c.Lookup(query, "service")
		if err != nil || found != match || (found && !slices.Equal(names, []string{"SERVICE"})) {
			t.Fatalf("lookup %s: %v %t %v", query, names, found, err)
		}
	}
	prefixes, err := a.MarshalPrefix(IgnoreIPv6)
	if err != nil || !slices.Equal(prefixes, []netip.Prefix{netip.MustParsePrefix("1.1.1.0/25")}) {
		t.Fatalf("%v %v", prefixes, err)
	}
	prefixes[0] = netip.Prefix{}
	ranges, err := a.MarshalIPRange(IgnoreIPv4)
	if err != nil || len(ranges) != 1 || ranges[0].From() != netip.MustParseAddr("2001:db8::") {
		t.Fatalf("%v %v", ranges, err)
	}
	if err := c.Remove(a, CaseRemoveEntry, IgnoreIPv4); err != nil {
		t.Fatal(err)
	}
	check("1.1.1.0/25")
	if _, err := a.MarshalPrefix(IgnoreIPv4); err == nil {
		t.Fatal("accepted empty address family")
	}
	if err := c.Remove(a, CaseRemoveEntry); err != nil || c.Len() != 0 {
		t.Fatalf("remove: %v", err)
	}
}
