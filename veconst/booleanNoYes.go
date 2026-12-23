package veconst

import "math"

type BooleanNoYes uint8

const (
	BooleanNo  BooleanNoYes = 0
	BooleanYes BooleanNoYes = 1
)

type BooleanNoYesFactoryType struct{}

var BooleanNoYesFactory BooleanNoYesFactoryType

func (BooleanNoYesFactoryType) New(v uint8) BooleanNoYes { return BooleanNoYes(v) }

func (BooleanNoYesFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return BooleanNoYes(v)
}

func (f BooleanNoYesFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (BooleanNoYesFactoryType) List() []BooleanNoYes {
	return []BooleanNoYes{BooleanNo, BooleanYes}
}

func (s BooleanNoYes) Idx() int {
	return int(s)
}

func (s BooleanNoYes) Valid() bool {
	switch s {
	case BooleanNo, BooleanYes:
		return true
	}
	return false
}

func (s BooleanNoYes) String() string {
	switch s {
	case BooleanNo:
		return "No"
	case BooleanYes:
		return "Yes"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s BooleanNoYes) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
