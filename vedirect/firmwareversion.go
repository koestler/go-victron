package vedirect

import (
	"context"
	"fmt"
)

// registerFirmwareVersion is VE_REG_APP_VER.
const registerFirmwareVersion uint16 = 0x0102

// FirmwareVersion is the version of a device's firmware. The zero value is a version which is not available.
type FirmwareVersion struct {
	available        bool
	major            int
	minor            int
	releaseCandidate string
}

// Available returns false if the version is unknown.
func (v FirmwareVersion) Available() bool {
	return v.available
}

// Major returns the major version, e.g. 1 for version 1.16.
func (v FirmwareVersion) Major() int {
	return v.major
}

// Minor returns the minor version, e.g. 16 for version 1.16.
func (v FirmwareVersion) Minor() int {
	return v.minor
}

// ReleaseCandidate returns an empty string for releases. Otherwise, it returns the letter "C" to "F" for products
// with 16 bit versions, or the number of the pre-release, e.g. "1", for products with 24 bit versions.
func (v FirmwareVersion) ReleaseCandidate() string {
	return v.releaseCandidate
}

// String returns the version formatted as e.g. "1.16", "C1.16" or "2.08-beta-01".
// It returns an empty string if the version is not available.
func (v FirmwareVersion) String() string {
	if !v.available {
		return ""
	}

	s := fmt.Sprintf("%d.%02d", v.major, v.minor)
	switch rc := v.releaseCandidate; {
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

// firmwareVersion24 decodes the value of the firmware version register. The lowest byte is an identifier,
// followed by 0xHHMMLL, where LL == 0xFF marks a release.
func firmwareVersion24(raw uint64) FirmwareVersion {
	version := raw >> 8 & 0xFFFFFF
	if version == 0xFFFFFF {
		return FirmwareVersion{}
	}

	v := FirmwareVersion{
		available: true,
		major:     hexDigits(uint8(version >> 16)),
		minor:     hexDigits(uint8(version >> 8)),
	}
	if pre := uint8(version); pre != 0xFF {
		v.releaseCandidate = fmt.Sprintf("%d", hexDigits(pre))
	}
	return v
}

// FirmwareVersion fetches the firmware version of the device. It is taken from the ping response if it contains
// one, otherwise it is read from the firmware version register.
func (vd *Vedirect) FirmwareVersion(ctx context.Context) (version FirmwareVersion, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("FirmwareVersion() begin")
		defer func() {
			vd.debugPrintf("FirmwareVersion end version=%v err=%v", version, err)
		}()
	}

	ping, err := vd.Ping(ctx)
	if err != nil {
		return
	}

	if version = ping.FirmwareVersion(); version.Available() {
		return
	}

	raw, err := vd.GetUint(ctx, registerFirmwareVersion)
	if err != nil {
		return
	}

	version = firmwareVersion24(raw)
	return
}
