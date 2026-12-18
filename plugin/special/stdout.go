package special

import (
	"encoding/json"
	"io"
	"os"
	"slices"

	"github.com/laincat/GeoIP/lib"
)

const (
	TypeStdout = "stdout"
	DescStdout = "Convert data to plaintext CIDR format and output to standard output"
)

func init() {
	lib.RegisterOutputConfigCreator(TypeStdout, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newStdout(action, data)
	})
	lib.RegisterOutputConverter(TypeStdout, &Stdout{
		Description: DescStdout,
	})
}

func newStdout(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
	var tmp struct {
		Want       []string   `json:"wantedList"`
		Exclude    []string   `json:"excludedList"`
		OnlyIPType lib.IPType `json:"onlyIPType"`
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	return &Stdout{
		Type:        TypeStdout,
		Action:      action,
		Description: DescStdout,
		Want:        tmp.Want,
		Exclude:     tmp.Exclude,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

type Stdout struct {
	Type        string
	Action      lib.Action
	Description string
	Want        []string
	Exclude     []string
	OnlyIPType  lib.IPType
}

func (s *Stdout) GetType() string {
	return s.Type
}

func (s *Stdout) GetAction() lib.Action {
	return s.Action
}

func (s *Stdout) GetDescription() string {
	return s.Description
}

func (s *Stdout) Output(container lib.Container) error {
	names := lib.OutputNames(container, s.Want, s.Exclude, nil)
	if len(s.Want) > 0 {
		slices.Sort(names)
	}
	for _, name := range names {
		entry, found := container.GetEntry(name)
		if !found {
			continue
		}

		cidrList, err := entry.MarshalText(lib.GetIgnoreIPType(s.OnlyIPType))
		if err != nil {
			continue
		}

		for _, cidr := range cidrList {
			io.WriteString(os.Stdout, cidr+"\n")
		}
	}

	return nil
}
