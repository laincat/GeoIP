package maxmind

import (
	"encoding/json"
	"log"

	"github.com/laincat/GeoIP/lib"
	"github.com/maxmind/mmdbwriter/v2"
	"github.com/maxmind/mmdbwriter/v2/mmdbtype"
	"github.com/oschwald/geoip2-golang/v2"
)

const (
	TypeGeoLite2CountryMMDBOut = "maxmindMMDB"
	DescGeoLite2CountryMMDBOut = "Convert data to MaxMind mmdb database format"
)

func init() {
	lib.RegisterOutputConfigCreator(TypeGeoLite2CountryMMDBOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newGeoLite2CountryMMDBOut(TypeGeoLite2CountryMMDBOut, DescGeoLite2CountryMMDBOut, action, data)
	})
	lib.RegisterOutputConverter(TypeGeoLite2CountryMMDBOut, &GeoLite2CountryMMDBOut{
		Description: DescGeoLite2CountryMMDBOut,
	})
}

type GeoLite2CountryMMDBOut struct {
	Type        string
	Action      lib.Action
	Description string
	OutputName  string
	OutputDir   string
	Want        []string
	Overwrite   []string
	Exclude     []string
	OnlyIPType  lib.IPType

	SourceMMDBURI string
}

func (g *GeoLite2CountryMMDBOut) GetType() string        { return g.Type }
func (g *GeoLite2CountryMMDBOut) GetAction() lib.Action  { return g.Action }
func (g *GeoLite2CountryMMDBOut) GetDescription() string { return g.Description }

func (g *GeoLite2CountryMMDBOut) Output(container lib.Container) error {
	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-Country",
		Description:             map[string]string{"en": "Customized GeoLite2 Country database"},
		Languages:               []string{"de", "en", "es", "fr", "ja", "pt-BR", "ru", "zh-CN"},
		RecordSize:              24,
		IncludeReservedNetworks: true,
		BuildEpoch:              lib.BuildEpoch(),
	})
	if err != nil {
		return err
	}
	if g.OutputName == defaultGeoLite2CountryMMDBOutputName {
		log.Printf("ℹ️ [type %s] build_epoch -> %s", g.Type, lib.BuildEpochString())
	}
	extra, err := g.GetExtraInfo()
	if err != nil {
		return err
	}

	updated := false
	for _, name := range lib.OutputNames(container, g.Want, g.Exclude, g.Overwrite) {
		entry, found := container.GetEntry(name)
		if !found {
			log.Printf("❌ entry %s not found", name)
			continue
		}
		record := g.countryRecord(entry.GetName(), extra)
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

func (g *GeoLite2CountryMMDBOut) countryRecord(name string, extra map[string]any) mmdbtype.Map {
	country := mmdbtype.Map{"iso_code": mmdbtype.String(name)}
	record := mmdbtype.Map{"country": country}
	if extra == nil {
		return record
	}
	info, ok := extra[name].(geoip2.Country)
	if !ok {
		log.Printf("⚠️ [type %s | action %s] not found extra info for list %s", g.Type, g.Action, name)
		return record
	}
	country["names"] = localizedNames(info.Country.Names)
	country["geoname_id"] = mmdbtype.Uint32(info.Country.GeoNameID)
	country["is_in_european_union"] = mmdbtype.Bool(info.Country.IsInEuropeanUnion)
	if info.Continent.Code != "" {
		record["continent"] = mmdbtype.Map{
			"names":      localizedNames(info.Continent.Names),
			"code":       mmdbtype.String(info.Continent.Code),
			"geoname_id": mmdbtype.Uint32(info.Continent.GeoNameID),
		}
	}
	return record
}

func localizedNames(names geoip2.Names) mmdbtype.Map {
	return mmdbtype.Map{
		"de": mmdbtype.String(names.German), "en": mmdbtype.String(names.English),
		"es": mmdbtype.String(names.Spanish), "fr": mmdbtype.String(names.French),
		"ja": mmdbtype.String(names.Japanese), "pt-BR": mmdbtype.String(names.BrazilianPortuguese),
		"ru": mmdbtype.String(names.Russian), "zh-CN": mmdbtype.String(names.SimplifiedChinese),
	}
}
