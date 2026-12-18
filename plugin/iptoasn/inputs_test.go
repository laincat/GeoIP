package iptoasn

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/laincat/GeoIP/lib"
)

func TestASNInputs(t *testing.T) {
	dir := t.TempDir()
	v4, v6 := filepath.Join(dir, "v4"), filepath.Join(dir, "v6")
	write := func(path, rows string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(rows), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(v4, "# sample\n1.1.1.0\t1.1.1.3\t00042\tUS\tFirst\torg\n1.1.1.4\t1.1.1.7\t0\tNone\tUnrouted\n")
	write(v6, "2001:db8::\t2001:db8::ffff\t42\tUS\tSecond\n")
	full := &IPToASNFullIn{IPv4File: v4, IPv6File: v6, Action: lib.ActionAdd}
	groups := &IPToASNIn{IPv4File: v4, IPv6File: v6, Action: lib.ActionAdd, Want: map[string][]string{"42": {"A", "B"}}}
	for _, input := range []lib.InputConverter{full, groups} {
		c, err := input.Input(lib.NewContainer())
		if err != nil {
			t.Fatal(err)
		}
		if input == full {
			e, ok := c.GetEntry("AS42")
			if !ok || c.Len() != 1 {
				t.Fatal("missing AS42 or imported ASN 0")
			}
			if org, _ := e.GetExtra("asn_org"); org != "First\torg" {
				t.Fatalf("unexpected org %q", org)
			}
		} else if c.Len() != 2 {
			t.Fatal("missing ASN group")
		}
		for ip, want := range map[string]bool{"1.1.1.3": true, "1.1.1.4": false, "2001:db8::ffff": true, "2001:db8::1:0": false} {
			names, found, err := c.Lookup(ip)
			if err != nil || found != want || (found && len(names) != c.Len()) {
				t.Fatalf("lookup %s: %v %v", ip, names, err)
			}
		}
	}
	for _, bad := range []string{"", "1.1.1.2\t1.1.1.1\t0\tNone\tBad\n", "bad\trow\n"} {
		write(v6, bad)
		for _, input := range []lib.InputConverter{full, groups} {
			c := lib.NewContainer()
			if _, err := input.Input(c); err == nil || c.Len() != 0 {
				t.Fatal("accepted partial ASN input")
			}
		}
	}
}
