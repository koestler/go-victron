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

// Factory is implemented by the XxxFactoryType of every enum.
type Factory[T Enum] interface {
	// List returns all known values.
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
