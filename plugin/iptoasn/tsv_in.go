package iptoasn

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/laincat/GeoIP/lib"
	"go4.org/netipx"
)

const (
	TypeIPToASN = "ipToASN"
	DescIPToASN = "Convert iptoasn.com IP-to-ASN TSV data to other formats"
)

func init() {
	lib.RegisterInputConfigCreator(TypeIPToASN, newIPToASNIn)
	lib.RegisterInputConverter(TypeIPToASN, &IPToASNIn{Description: DescIPToASN})
}

type inputFiles struct {
	IPv4File   string     `json:"ipv4"`
	IPv6File   string     `json:"ipv6"`
	OnlyIPType lib.IPType `json:"onlyIPType"`
}

func (f *inputFiles) defaults() {
	if strings.TrimSpace(f.IPv4File) == "" && strings.TrimSpace(f.IPv6File) == "" {
		f.IPv4File = filepath.Join("iptoasn", "ip2asn-v4.tsv")
		f.IPv6File = filepath.Join("iptoasn", "ip2asn-v6.tsv")
	}
}

func newIPToASNIn(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	var args struct {
		inputFiles
		Want lib.WantedListExtended `json:"wantedList"`
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &args); err != nil {
			return nil, err
		}
	}
	args.defaults()
	want := args.Want.ASNLists()
	if len(want) == 0 {
		return nil, fmt.Errorf("❌ [type %s | action %s] wantedList must be specified with the ASNs you want to group", TypeIPToASN, action)
	}
	return &IPToASNIn{
		Type: TypeIPToASN, Action: action, Description: DescIPToASN,
		IPv4File: args.IPv4File, IPv6File: args.IPv6File, OnlyIPType: args.OnlyIPType, Want: want,
	}, nil
}

type IPToASNIn struct {
	Type        string
	Action      lib.Action
	Description string
	IPv4File    string
	IPv6File    string
	Want        map[string][]string
	OnlyIPType  lib.IPType
}

func (g *IPToASNIn) GetType() string        { return g.Type }
func (g *IPToASNIn) GetAction() lib.Action  { return g.Action }
func (g *IPToASNIn) GetDescription() string { return g.Description }

func (g *IPToASNIn) Input(container lib.Container) (lib.Container, error) {
	files := inputFiles{g.IPv4File, g.IPv6File, g.OnlyIPType}
	entries := make(map[string]*lib.Entry)
	err := files.scan(func(r netipx.IPRange, asn, _ string) (bool, error) {
		for _, name := range g.Want[asn] {
			if err := lib.AddIPRangeToEntries(entries, name, r); err != nil {
				return false, err
			}
		}
		return len(g.Want[asn]) > 0, nil
	})
	if err != nil {
		return nil, err
	}
	return lib.ApplyEntries(container, entries, g.Action, g.OnlyIPType)
}
