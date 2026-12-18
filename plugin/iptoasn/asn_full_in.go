package iptoasn

import (
	"encoding/json"

	"github.com/laincat/GeoIP/lib"
	"go4.org/netipx"
)

const (
	TypeIPToASNFull = "ipToASNFull"
	DescIPToASNFull = "Import full iptoasn.com ASN dump with org names"
)

func init() {
	lib.RegisterInputConfigCreator(TypeIPToASNFull, newIPToASNFullIn)
	lib.RegisterInputConverter(TypeIPToASNFull, &IPToASNFullIn{Description: DescIPToASNFull})
}

func newIPToASNFullIn(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	var files inputFiles
	if len(data) > 0 {
		if err := json.Unmarshal(data, &files); err != nil {
			return nil, err
		}
	}
	files.defaults()
	return &IPToASNFullIn{
		Type: TypeIPToASNFull, Action: action, Description: DescIPToASNFull,
		IPv4File: files.IPv4File, IPv6File: files.IPv6File, OnlyIPType: files.OnlyIPType,
	}, nil
}

type IPToASNFullIn struct {
	Type        string
	Action      lib.Action
	Description string
	IPv4File    string
	IPv6File    string
	OnlyIPType  lib.IPType
}

func (g *IPToASNFullIn) GetType() string        { return g.Type }
func (g *IPToASNFullIn) GetAction() lib.Action  { return g.Action }
func (g *IPToASNFullIn) GetDescription() string { return g.Description }

func (g *IPToASNFullIn) Input(container lib.Container) (lib.Container, error) {
	files := inputFiles{g.IPv4File, g.IPv6File, g.OnlyIPType}
	entries := make(map[string]*lib.Entry)
	err := files.scan(func(r netipx.IPRange, asn, org string) (bool, error) {
		entry := entries[asn]
		if entry == nil {
			entry = lib.NewEntry("AS" + asn)
			entry.SetExtra("asn_org", org)
			entries[asn] = entry
		}
		return true, entry.AddIPRange(r)
	})
	if err != nil {
		return nil, err
	}
	return lib.ApplyEntries(container, entries, g.Action, g.OnlyIPType)
}
