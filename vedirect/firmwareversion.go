package vedirect

import (
	"fmt"
)

// registerFirmwareVersion is VE_REG_APP_VER.
const registerFirmwareVersion uint16 = 0x0102

// FirmwareVersion is the version of a device's firmware.
type FirmwareVersion interface {
	// Available returns false if the version is unknown.
	Available() bool
	// Major returns the major version, e.g. 1 for version 1.16.
	Major() int
	// Minor returns the minor version, e.g. 16 for version 1.16.
	Minor() int
	// ReleaseCandidate returns an empty string for releases. Otherwise, it returns the letter "C" to "F" for products
	// with 16 bit versions, or the number of the pre-release, e.g. "1", for products with 24 bit versions.
	ReleaseCandidate() string
	// String returns the version formatted as e.g. "1.16", "C1.16" or "2.08-beta-01".
	// It returns an empty string if the version is not available.
	String() string
}

// FirmwareVersion16b is a firmware version as encoded in a 16 bit ping response. The zero value is a version
// which is not available.
type FirmwareVersion16b struct {
	raw PingResponse
}

// Available returns false if the version is unknown.
func (v FirmwareVersion16b) Available() bool {
	return v.raw&0x0FFF != 0x0FFF
}

// Major returns the major version, e.g. 1 for version 1.16.
func (v FirmwareVersion16b) Major() int {
	if !v.Available() {
		return 0
	}
	return hexDigits(uint8(v.raw>>8) & 0x0F)
}

// Minor returns the minor version, e.g. 16 for version 1.16.
func (v FirmwareVersion16b) Minor() int {
	if !v.Available() {
		return 0
	}
	return hexDigits(uint8(v.raw))
}

// ReleaseCandidate returns an empty string for releases, otherwise the letter "C" to "F".
func (v FirmwareVersion16b) ReleaseCandidate() string {
	if !v.Available() || v.raw.Type() != FirmwareReleaseCandidate {
		return ""
	}
	return string('C' + rune(v.raw>>12&0x03))
}

// String returns the version formatted as e.g. "1.16" or "D1.01". It returns an empty string if not available.
func (v FirmwareVersion16b) String() string {
	return formatFirmwareVersion(v)
}

// FirmwareVersion24b is a firmware version as encoded in the firmware version register, consisting of an
// identifier byte followed by 0xHHMMLL, where LL == 0xFF marks a release. The zero value is a version which
// is not available.
type FirmwareVersion24b struct {
	raw uint64
}

// Available returns false if the version is unknown.
func (v FirmwareVersion24b) Available() bool {
	return v.raw>>8&0xFFFFFF != 0xFFFFFF
}

// Major returns the major version, e.g. 1 for version 1.16.
func (v FirmwareVersion24b) Major() int {
	if !v.Available() {
		return 0
	}
	return hexDigits(uint8(v.raw >> 24))
}

// Minor returns the minor version, e.g. 16 for version 1.16.
func (v FirmwareVersion24b) Minor() int {
	if !v.Available() {
		return 0
	}
	return hexDigits(uint8(v.raw >> 16))
}

// ReleaseCandidate returns an empty string for releases, otherwise the number of the pre-release, e.g. "1".
func (v FirmwareVersion24b) ReleaseCandidate() string {
	if !v.Available() {
		return ""
	}
	if pre := uint8(v.raw >> 8); pre != 0xFF {
		return fmt.Sprintf("%d", hexDigits(pre))
	}
	return ""
}

// String returns the version formatted as e.g. "2.08" or "2.08-beta-01". It returns an empty string if not
// available.
func (v FirmwareVersion24b) String() string {
	return formatFirmwareVersion(v)
}

// formatFirmwareVersion formats a FirmwareVersion as e.g. "1.16", "C1.16" or "2.08-beta-01".
func formatFirmwareVersion(v FirmwareVersion) string {
	if !v.Available() {
		return ""
	}

	s := fmt.Sprintf("%d.%02d", v.Major(), v.Minor())
	switch rc := v.ReleaseCandidate(); {
	case rc == "":
		return s
	case rc >= "C":
		return rc + s
	default:
		return fmt.Sprintf("%s-beta-%02s", s, rc)
	}
}

// hexDigits reads the hex representation of b as a decimal number, e.g. 0x16 is 16.
func hexDigits(b uint8) int {
	return int(b>>4)*10 + int(b&0x0F)
}
