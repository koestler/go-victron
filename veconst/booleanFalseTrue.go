package veconst

import "math"

type BooleanFalseTrue uint8

const (
	BooleanFalse BooleanFalseTrue = 0
	BooleanTrue  BooleanFalseTrue = 1
)

type BooleanFalseTrueFactoryType struct{}

var BooleanFalseTrueFactory BooleanFalseTrueFactoryType

func (BooleanFalseTrueFactoryType) New(v uint8) BooleanFalseTrue { return BooleanFalseTrue(v) }

func (BooleanFalseTrueFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return BooleanFalseTrue(v)
}

func (f BooleanFalseTrueFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (BooleanFalseTrueFactoryType) List() []BooleanFalseTrue {
	return []BooleanFalseTrue{BooleanFalse, BooleanTrue}
}

func (s BooleanFalseTrue) Idx() int {
	return int(s)
}

func (s BooleanFalseTrue) Valid() bool {
	switch s {
	case BooleanFalse, BooleanTrue:
		return true
	}
	return false
}

func (s BooleanFalseTrue) String() string {
	switch s {
	case BooleanFalse:
		return "False"
	case BooleanTrue:
		return "True"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s BooleanFalseTrue) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
