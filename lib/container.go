package lib

import (
	"fmt"
	"net/netip"
	"strings"

	"go4.org/netipx"
)

type Container interface {
	GetEntry(name string) (*Entry, bool)
	Len() int
	Add(entry *Entry, opts ...IgnoreIPOption) error
	Remove(entry *Entry, rCase CaseRemove, opts ...IgnoreIPOption) error
	Loop() <-chan *Entry
	Lookup(ipOrCidr string, searchList ...string) ([]string, bool, error)
}

type container struct {
	entries map[string]*Entry
}

func NewContainer() Container {
	return &container{entries: make(map[string]*Entry)}
}

func (c *container) GetEntry(name string) (*Entry, bool) {
	entry, found := c.entries[strings.ToUpper(strings.TrimSpace(name))]
	return entry, found
}

func (c *container) Len() int { return len(c.entries) }

func (c *container) Loop() <-chan *Entry {
	// Snapshot synchronously so callers can remove entries or stop early.
	ch := make(chan *Entry, len(c.entries))
	for _, entry := range c.entries {
		ch <- entry
	}
	close(ch)
	return ch
}

func ignoredFamily(opts []IgnoreIPOption) IPType {
	var ignore IPType
	for _, opt := range opts {
		if opt != nil {
			ignore = opt()
		}
	}
	return ignore
}

func (c *container) Add(entry *Entry, opts ...IgnoreIPOption) error {
	ignore := ignoredFamily(opts)
	if existing, found := c.GetEntry(entry.name); found {
		return existing.applySets(entry, ignore, (*netipx.IPSetBuilder).AddSet)
	}
	entry.clearFamily(ignore)
	c.entries[entry.name] = entry
	return nil
}

func (c *container) Remove(entry *Entry, rCase CaseRemove, opts ...IgnoreIPOption) error {
	existing, found := c.GetEntry(entry.name)
	if !found {
		return fmt.Errorf("entry %s not found", entry.name)
	}
	ignore := ignoredFamily(opts)
	switch rCase {
	case CaseRemovePrefix:
		return existing.applySets(entry, ignore, (*netipx.IPSetBuilder).RemoveSet)
	case CaseRemoveEntry:
		switch ignore {
		case IPv4:
			existing.clearFamily(IPv6)
		case IPv6:
			existing.clearFamily(IPv4)
		default:
			delete(c.entries, entry.name)
		}
		return nil
	default:
		return fmt.Errorf("unknown remove case %d", rCase)
	}
}

func (e *Entry) clearFamily(family IPType) {
	switch family {
	case IPv4:
		e.ipv4Builder, e.ipv4Set = nil, nil
	case IPv6:
		e.ipv6Builder, e.ipv6Set = nil, nil
	}
}

func (e *Entry) applySets(src *Entry, ignore IPType, apply func(*netipx.IPSetBuilder, *netipx.IPSet)) error {
	if err := src.buildIPSet(); err != nil {
		return err
	}
	if ignore != IPv4 && src.ipv4Set != nil {
		if e.ipv4Builder == nil {
			e.ipv4Builder = new(netipx.IPSetBuilder)
		}
		apply(e.ipv4Builder, src.ipv4Set)
		e.ipv4Set = nil
	}
	if ignore != IPv6 && src.ipv6Set != nil {
		if e.ipv6Builder == nil {
			e.ipv6Builder = new(netipx.IPSetBuilder)
		}
		apply(e.ipv6Builder, src.ipv6Set)
		e.ipv6Set = nil
	}
	return nil
}

func (c *container) Lookup(ipOrCidr string, searchList ...string) ([]string, bool, error) {
	var addr netip.Addr
	var prefix netip.Prefix
	var err error
	if strings.Contains(ipOrCidr, "/") {
		prefix, err = netip.ParsePrefix(ipOrCidr)
		addr = prefix.Addr()
	} else {
		addr, err = netip.ParseAddr(ipOrCidr)
	}
	if err != nil {
		return nil, false, err
	}
	addr = addr.Unmap()
	search := make(map[string]bool, len(searchList))
	for _, name := range searchList {
		if name = strings.ToUpper(strings.TrimSpace(name)); name != "" {
			search[name] = true
		}
	}

	result := make([]string, 0, 8)
	for name, entry := range c.entries {
		if len(search) > 0 && !search[name] {
			continue
		}
		if addr.Is4() && !entry.hasIPv4Builder() || addr.Is6() && !entry.hasIPv6Builder() {
			continue
		}
		if err := entry.buildIPSet(); err != nil {
			return nil, false, err
		}
		set := entry.ipv6Set
		if addr.Is4() {
			set = entry.ipv4Set
		}
		if prefix.IsValid() && set.ContainsPrefix(prefix) || !prefix.IsValid() && set.Contains(addr) {
			result = append(result, name)
		}
	}
	return result, len(result) > 0, nil
}
