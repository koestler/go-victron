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
}

type EnumFactory interface {
	NewEnum(v int) Enum
}

type EnumSetFactory interface {
	NewFieldList(v uint) EnumSet
}

type Factory[T Enum] interface {
	List() []T
}

// IntToStringMap maps the idx of all known values of the factory to their string representation.
func IntToStringMap[T Enum](f Factory[T]) map[int]string {
	list := f.List()
	ret := make(map[int]string, len(list))
	for _, v := range list {
		ret[v.Idx()] = v.String()
	}
	return ret
}
