package veconst

import "math"

type InverterFrequency uint8

const (
	InverterFrequency60Hz InverterFrequency = 0
	InverterFrequency50Hz InverterFrequency = 1
)

type InverterFrequencyFactoryType struct{}

var InverterFrequencyFactory InverterFrequencyFactoryType

func (InverterFrequencyFactoryType) New(v uint8) InverterFrequency { return InverterFrequency(v) }

func (InverterFrequencyFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return InverterFrequency(v)
}

func (f InverterFrequencyFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (InverterFrequencyFactoryType) List() []InverterFrequency {
	return []InverterFrequency{InverterFrequency60Hz, InverterFrequency50Hz}
}

func (s InverterFrequency) Idx() int {
	return int(s)
}

func (s InverterFrequency) Valid() bool {
	switch s {
	case InverterFrequency60Hz, InverterFrequency50Hz:
		return true
	}
	return false
}

func (s InverterFrequency) String() string {
	switch s {
	case InverterFrequency60Hz:
		return "60 Hz"
	case InverterFrequency50Hz:
		return "50 Hz"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s InverterFrequency) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
