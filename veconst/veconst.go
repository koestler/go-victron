// Package veconst contains various enum values used by the VE.Direct, the VE.Bus and the BLE protocols.
package veconst

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"slices"
)

type Enum interface {
	Idx() int
	String() string
	// Valid returns true when the value is a known enum value.
	Valid() bool
}

type EnumSet interface {
	Fields() map[Enum]bool
	// SetNames returns the names of all set fields ordered by their idx.
	SetNames() []string
	Valid() bool
}

type EnumFactory interface {
	NewEnum(v int) Enum
	IntToStringMap() map[int]string
}

type EnumSetFactory interface {
	NewFieldList(v uint) EnumSet
	IntToStringMap() map[int]string
}

type factory[T Enum] interface {
	List() []T
}

// IntToStringMap maps the idx of all known values of the factory to their string representation.
func intToStringMap[T Enum](f factory[T]) map[int]string {
	list := f.List()
	ret := make(map[int]string, len(list))
	for _, v := range list {
		ret[v.Idx()] = v.String()
	}
	return ret
}

// knownBits returns a bitmask with the bit set for the idx of every known value of the factory.
func knownBits[T Enum](f factory[T]) uint32 {
	var known uint32
	for _, v := range f.List() {
		known |= 1 << v.Idx()
	}
	return known
}

// setNames returns the names of all set fields of s ordered by their idx.
func setNames(s EnumSet) []string {
	fields := s.Fields()
	var set []Enum
	for f, isSet := range fields {
		if !isSet {
			continue
		}
		set = append(set, f)
	}
	slices.SortFunc(set, func(a, b Enum) int { return cmp.Compare(a.Idx(), b.Idx()) })

	names := make([]string, len(set))
	for i, f := range set {
		names[i] = f.String()
	}
	return names
}

// marshalSet encodes the set as a JSON array of the names of its set fields.
func marshalSet(s EnumSet) ([]byte, error) {
	return json.Marshal(s.SetNames())
}

// invalidEnum is returned by the factories for raw values that do not fit the enum's underlying type.
type invalidEnum struct{ raw int }

func (e invalidEnum) Idx() int       { return e.raw }
func (e invalidEnum) String() string { return fmt.Sprintf("invalid(%d)", e.raw) }
func (invalidEnum) Valid() bool      { return false }

// invalidEnumSet is returned by the factories for raw values that do not fit the set's underlying type.
type invalidEnumSet struct{ raw uint }

func (invalidEnumSet) Fields() map[Enum]bool { return map[Enum]bool{} }
func (invalidEnumSet) Valid() bool           { return false }

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (e invalidEnum) MarshalText() ([]byte, error) {
	return []byte(e.String()), nil
}

// SetNames returns the names of all set fields of the invalid enum set.
func (s invalidEnumSet) SetNames() []string { return setNames(s) }

// MarshalJSON encodes the value as an array of the names of its set fields.
func (s invalidEnumSet) MarshalJSON() ([]byte, error) { return marshalSet(s) }
