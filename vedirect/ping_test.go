package vedirect_test

import (
	"testing"

	"github.com/koestler/go-victron/vedirect"
)

func TestPingResponse(t *testing.T) {
	for _, tc := range []struct {
		raw              vedirect.PingResponse
		firmwareType     vedirect.FirmwareType
		available        bool
		major, minor     int
		releaseCandidate string
		str              string
	}{
		{0x4116, vedirect.FirmwareApplication, true, 1, 16, "", "application 1.16"},
		{0xD101, vedirect.FirmwareReleaseCandidate, true, 1, 1, "D", "release candidate D1.01"},
		{0x3FFF, vedirect.FirmwareBootloader, false, 0, 0, "", "bootloader"},
		{0x7FFF, vedirect.FirmwareApplication, false, 0, 0, "", "application"},
		{0xBFFF, vedirect.FirmwareTester, false, 0, 0, "", "tester"},
		{0xFFFF, vedirect.FirmwareReleaseCandidate, false, 0, 0, "", "release candidate"},
	} {
		if got := tc.raw.Type(); got != tc.firmwareType {
			t.Errorf("0x%x: Type: expected %v but got %v", uint16(tc.raw), tc.firmwareType, got)
		}
		v := tc.raw.FirmwareVersion()
		if v.Available() != tc.available || v.Major() != tc.major || v.Minor() != tc.minor ||
			v.ReleaseCandidate() != tc.releaseCandidate {
			t.Errorf("0x%x: unexpected FirmwareVersion: %#v", uint16(tc.raw), v)
		}
		if got := tc.raw.String(); got != tc.str {
			t.Errorf("0x%x: String: expected %q but got %q", uint16(tc.raw), tc.str, got)
		}
	}
}
