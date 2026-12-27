package vedirect

import "fmt"

// FirmwareType is the firmware type reported by a ping response.
type FirmwareType uint8

const (
	FirmwareBootloader       FirmwareType = 0
	FirmwareApplication      FirmwareType = 1
	FirmwareTester           FirmwareType = 2
	FirmwareReleaseCandidate FirmwareType = 3
)

func (t FirmwareType) String() string {
	switch t {
	case FirmwareBootloader:
		return "bootloader"
	case FirmwareApplication:
		return "application"
	case FirmwareTester:
		return "tester"
	case FirmwareReleaseCandidate:
		return "release candidate"
	}
	return fmt.Sprintf("unknown(%d)", uint8(t))
}

// PingResponse is the raw 16 bit value of a ping response, e.g. 0x4116.
type PingResponse uint16

// Type returns the firmware type, given by the two most significant bits.
func (p PingResponse) Type() FirmwareType {
	return FirmwareType(p >> 14)
}

// FirmwareVersion returns the version contained in the response. It is not available for products with 24 bit
// firmware versions, which respond with 0xYFFF where only the type is encoded.
func (p PingResponse) FirmwareVersion() FirmwareVersion {
	if p&0x0FFF == 0x0FFF {
		return FirmwareVersion{}
	}

	v := FirmwareVersion{
		available: true,
		major:     hexDigits(uint8(p>>8) & 0x0F),
		minor:     hexDigits(uint8(p)),
	}
	if p.Type() == FirmwareReleaseCandidate {
		v.releaseCandidate = string('C' + rune(p>>12&0x03))
	}
	return v
}

func (p PingResponse) String() string {
	if v := p.FirmwareVersion(); v.Available() {
		return fmt.Sprintf("%s %s", p.Type(), v)
	}
	return p.Type().String()
}
