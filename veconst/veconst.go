// Package veconst contains various enum values used by the VE.Direct, the VE.Bus and the BLE protocols.
package veconst

type Enum interface {
	Idx() int
	String() string
	// Valid returns true when the value is a known enum value.
	Valid() bool
}

type EnumSet interface {
	Fields() map[Enum]bool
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
