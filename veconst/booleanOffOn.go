package veconst

import "math"

type BooleanOffOn uint8

const (
	BooleanOff BooleanOffOn = 0
	BooleanOn  BooleanOffOn = 1
)

type BooleanOffOnFactoryType struct{}

var BooleanOffOnFactory BooleanOffOnFactoryType

func (BooleanOffOnFactoryType) New(v uint8) BooleanOffOn { return BooleanOffOn(v) }

func (BooleanOffOnFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return BooleanOffOn(v)
}

func (f BooleanOffOnFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (BooleanOffOnFactoryType) List() []BooleanOffOn {
	return []BooleanOffOn{BooleanOff, BooleanOn}
}

func (s BooleanOffOn) Idx() int {
	return int(s)
}

func (s BooleanOffOn) Valid() bool {
	switch s {
	case BooleanOff, BooleanOn:
		return true
	}
	return false
}

func (s BooleanOffOn) String() string {
	switch s {
	case BooleanOff:
		return "Off"
	case BooleanOn:
		return "On"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s BooleanOffOn) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
