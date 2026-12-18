package lib

import (
	"slices"
	"strings"
)

// OutputNames preserves explicit wants in configuration order. Otherwise it
// sorts the remaining names and writes overrides last, in priority order.
func OutputNames(c Container, wanted, excluded, overwrite []string) []string {
	skip := make(map[string]bool, len(excluded)+len(overwrite))
	for _, name := range excluded {
		if name = strings.ToUpper(strings.TrimSpace(name)); name != "" {
			skip[name] = true
		}
	}
	filter := func(raw []string) []string {
		names := make([]string, 0, len(raw))
		for _, name := range raw {
			if name = strings.ToUpper(strings.TrimSpace(name)); name != "" && !skip[name] {
				names = append(names, name)
			}
		}
		return names
	}
	if names := filter(wanted); len(names) > 0 {
		return names
	}
	last := filter(overwrite)
	for _, name := range last {
		skip[name] = true
	}
	names := make([]string, 0, c.Len())
	for entry := range c.Loop() {
		if !skip[entry.name] {
			names = append(names, entry.name)
		}
	}
	slices.Sort(names)
	return append(names, last...)
}
