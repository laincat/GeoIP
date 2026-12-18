package iptoasn

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"github.com/laincat/GeoIP/lib"
	"go4.org/netipx"
)

type visitRow func(netipx.IPRange, string, string) (bool, error)

func (f inputFiles) scan(visit visitRow) error {
	if f.IPv4File == "" && f.IPv6File == "" {
		return fmt.Errorf("missing ASN input files")
	}
	// The first organization wins, including when both families mention the ASN.
	for _, path := range []string{f.IPv4File, f.IPv6File} {
		if path != "" {
			if err := f.scanFile(path, visit); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
	}
	return nil
}

func (f inputFiles) scanFile(path string, visit visitRow) error {
	rc, err := lib.OpenMaybeGzip(path)
	if err != nil {
		return err
	}
	defer rc.Close()
	scanner := bufio.NewScanner(rc)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	matched := false
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		r, asn, org, err := parseRow(line)
		if err != nil {
			return err
		}
		if asn == "0" || lib.SkipByIPType(r, f.OnlyIPType) {
			continue
		}
		added, err := visit(r, asn, org)
		if err != nil {
			return err
		}
		matched = matched || added
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if !matched {
		return fmt.Errorf("matched no ASN, check wantedList and onlyIPType")
	}
	return nil
}

// Validate every row before filtering. The organization can contain tabs.
func parseRow(line string) (netipx.IPRange, string, string, error) {
	first, rest, _ := strings.Cut(line, "\t")
	last, rest, _ := strings.Cut(rest, "\t")
	number, rest, _ := strings.Cut(rest, "\t")
	_, org, ok := strings.Cut(rest, "\t")
	if !ok {
		return netipx.IPRange{}, "", "", fmt.Errorf("ASN row requires five columns")
	}
	asn, err := strconv.ParseUint(strings.TrimSpace(number), 10, 32)
	if err != nil {
		return netipx.IPRange{}, "", "", fmt.Errorf("invalid ASN: %w", err)
	}
	start, ok := lib.ParseAddrString(first)
	if !ok {
		return netipx.IPRange{}, "", "", fmt.Errorf("invalid ASN start address")
	}
	end, ok := lib.ParseAddrString(last)
	if !ok {
		return netipx.IPRange{}, "", "", fmt.Errorf("invalid ASN end address")
	}
	r := netipx.IPRangeFrom(start, end)
	if !r.IsValid() {
		return netipx.IPRange{}, "", "", fmt.Errorf("invalid ASN address range")
	}
	return r, strconv.FormatUint(asn, 10), strings.TrimSpace(org), nil
}
