package veconst

import "math"

type BooleanDisabledEnabled uint8

const (
	BooleanDisabled BooleanDisabledEnabled = 0
	BooleanEnabled  BooleanDisabledEnabled = 1
)

type BooleanDisabledEnabledFactoryType struct{}

var BooleanDisabledEnabledFactory BooleanDisabledEnabledFactoryType

func (BooleanDisabledEnabledFactoryType) New(v uint8) BooleanDisabledEnabled {
	return BooleanDisabledEnabled(v)
}

func (BooleanDisabledEnabledFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return BooleanDisabledEnabled(v)
}

func (f BooleanDisabledEnabledFactoryType) IntToStringMap() map[int]string {
	return intToStringMap(f)
}

func (BooleanDisabledEnabledFactoryType) List() []BooleanDisabledEnabled {
	return []BooleanDisabledEnabled{BooleanDisabled, BooleanEnabled}
}

func (s BooleanDisabledEnabled) Idx() int {
	return int(s)
}

func (s BooleanDisabledEnabled) Valid() bool {
	switch s {
	case BooleanDisabled, BooleanEnabled:
		return true
	}
	return false
}

func (s BooleanDisabledEnabled) String() string {
	switch s {
	case BooleanDisabled:
		return "Disabled"
	case BooleanEnabled:
		return "Enabled"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s BooleanDisabledEnabled) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
