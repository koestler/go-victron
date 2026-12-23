package veconst

import "math"

type MultiRsActiveInput uint8

const (
	MultiRsActiveInputAC1          MultiRsActiveInput = 0
	MultiRsActiveInputAC2          MultiRsActiveInput = 1
	MultiRsActiveInputNotConnected MultiRsActiveInput = 2
	MultiRsActiveInputUnknown      MultiRsActiveInput = 3
)

type MultiRsActiveInputFactoryType struct{}

var MultiRsActiveInputFactory MultiRsActiveInputFactoryType

func (MultiRsActiveInputFactoryType) New(v uint8) MultiRsActiveInput { return MultiRsActiveInput(v) }

func (MultiRsActiveInputFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return MultiRsActiveInput(v)
}

func (f MultiRsActiveInputFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (MultiRsActiveInputFactoryType) List() []MultiRsActiveInput {
	return []MultiRsActiveInput{
		MultiRsActiveInputAC1,
		MultiRsActiveInputAC2,
		MultiRsActiveInputNotConnected,
		MultiRsActiveInputUnknown,
	}
}

func (s MultiRsActiveInput) Idx() int {
	return int(s)
}

func (s MultiRsActiveInput) Valid() bool {
	switch s {
	case MultiRsActiveInputAC1, MultiRsActiveInputAC2, MultiRsActiveInputNotConnected, MultiRsActiveInputUnknown:
		return true
	}
	return false
}

func (s MultiRsActiveInput) String() string {
	switch s {
	case MultiRsActiveInputAC1:
		return "AC in 1"
	case MultiRsActiveInputAC2:
		return "AC in 2"
	case MultiRsActiveInputNotConnected:
		return "Not Connected"
	case MultiRsActiveInputUnknown:
		return "Unknown"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s MultiRsActiveInput) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
