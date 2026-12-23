package veconst

import "math"

type BooleanInactiveActive uint8

const (
	BooleanInactive BooleanInactiveActive = 0
	BooleanActive   BooleanInactiveActive = 1
)

type BooleanInactiveActiveFactoryType struct{}

var BooleanInactiveActiveFactory BooleanInactiveActiveFactoryType

func (BooleanInactiveActiveFactoryType) New(v uint8) BooleanInactiveActive {
	return BooleanInactiveActive(v)
}

func (BooleanInactiveActiveFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return BooleanInactiveActive(v)
}

func (f BooleanInactiveActiveFactoryType) IntToStringMap() map[int]string {
	return intToStringMap(f)
}

func (BooleanInactiveActiveFactoryType) List() []BooleanInactiveActive {
	return []BooleanInactiveActive{BooleanInactive, BooleanActive}
}

func (s BooleanInactiveActive) Idx() int {
	return int(s)
}

func (s BooleanInactiveActive) Valid() bool {
	switch s {
	case BooleanInactive, BooleanActive:
		return true
	}
	return false
}

func (s BooleanInactiveActive) String() string {
	switch s {
	case BooleanInactive:
		return "Inactive"
	case BooleanActive:
		return "Active"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s BooleanInactiveActive) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
