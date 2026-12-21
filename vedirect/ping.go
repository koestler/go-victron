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

// Major returns the major version, read directly from the hex representation (0x0116 is 1.16).
func (p PingResponse) Major() uint8 {
	return uint8(p>>8) & 0x0F
}

// Minor returns the minor version, read directly from the hex representation (0x0116 is 1.16).
func (p PingResponse) Minor() uint8 {
	return uint8(p)
}

// ReleaseCandidate returns the release candidate letter ('C'..'F') if Type is FirmwareReleaseCandidate, else 0.
func (p PingResponse) ReleaseCandidate() rune {
	if p.Type() != FirmwareReleaseCandidate {
		return 0
	}
	return 'C' + rune(p>>12&0x03)
}

// Version returns the version formatted as e.g. "1.16"; release candidates are prefixed with their letter.
func (p PingResponse) Version() string {
	s := fmt.Sprintf("%x.%02x", p.Major(), p.Minor())
	if rc := p.ReleaseCandidate(); rc != 0 {
		s = string(rc) + s
	}
	return s
}

func (p PingResponse) String() string {
	return fmt.Sprintf("%s %s", p.Type(), p.Version())
}
