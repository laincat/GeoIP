package maxmind

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/laincat/GeoIP/lib"
	"github.com/maxmind/mmdbwriter/v2"
	"github.com/maxmind/mmdbwriter/v2/mmdbtype"
)

const (
	TypeASNMMDBOut = "asnMMDB"
	DescASNMMDBOut = "Convert ASN entries to GeoLite2-ASN compatible mmdb"
)

func init() {
	lib.RegisterOutputConfigCreator(TypeASNMMDBOut, newASNMMDBOut)
	lib.RegisterOutputConverter(TypeASNMMDBOut, &ASNMMDBOut{Description: DescASNMMDBOut})
}

func newASNMMDBOut(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
	var tmp struct {
		OutputName string     `json:"outputName"`
		OutputDir  string     `json:"outputDir"`
		Exclude    []string   `json:"excludedList"`
		OnlyIPType lib.IPType `json:"onlyIPType"`
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}
	if tmp.OutputName == "" {
		tmp.OutputName = "GeoLite2-ASN.mmdb"
	}
	if tmp.OutputDir == "" {
		tmp.OutputDir = defaultMaxmindOutputDir
	}
	return &ASNMMDBOut{
		Type:        TypeASNMMDBOut,
		Action:      action,
		Description: DescASNMMDBOut,
		OutputName:  tmp.OutputName,
		OutputDir:   tmp.OutputDir,
		Exclude:     tmp.Exclude,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

type ASNMMDBOut struct {
	Type        string
	Action      lib.Action
	Description string
	OutputName  string
	OutputDir   string
	Exclude     []string
	OnlyIPType  lib.IPType
}

func (g *ASNMMDBOut) GetType() string        { return g.Type }
func (g *ASNMMDBOut) GetAction() lib.Action  { return g.Action }
func (g *ASNMMDBOut) GetDescription() string { return g.Description }

func (g *ASNMMDBOut) Output(container lib.Container) error {
	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-ASN",
		Description:             map[string]string{"en": "iptoasn.com ASN database (GeoLite2-ASN compatible)"},
		Languages:               []string{"en"},
		RecordSize:              24,
		IncludeReservedNetworks: true,
		BuildEpoch:              lib.BuildEpoch(),
	})
	if err != nil {
		return err
	}

	updated := false
	for _, name := range lib.OutputNames(container, nil, g.Exclude, nil) {
		entry, found := container.GetEntry(name)
		if !found {
			log.Printf("❌ entry %s not found", name)
			continue
		}
		asn, err := strconv.ParseUint(strings.TrimPrefix(entry.GetName(), "AS"), 10, 32)
		if err != nil {
			return fmt.Errorf("❌ [type %s | action %s] entry %s is not a valid ASN name", g.Type, g.Action, name)
		}
		org, _ := entry.GetExtra("asn_org")
		record := mmdbtype.Map{
			"autonomous_system_number":       mmdbtype.Uint32(asn),
			"autonomous_system_organization": mmdbtype.String(org),
		}
		if err := insertEntry(writer, entry, g.OnlyIPType, record); err != nil {
			return err
		}
		updated = true
	}
	if !updated {
		return nil
	}
	return writeMMDB(writer, g.OutputDir, g.OutputName, g.Type)
}
