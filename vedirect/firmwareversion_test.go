package vedirect

import "testing"

func TestFirmwareVersion24(t *testing.T) {
	for raw, expect := range map[uint64]string{
		0x0208FF00: "2.08",
		0x02160100: "2.16-beta-01",
		0x02081200: "2.08-beta-12",
		0xFFFFFF00: "",
	} {
		v := FirmwareVersion24b{raw: raw}
		if got := v.String(); got != expect {
			t.Errorf("0x%x: expected %q but got %q", raw, expect, got)
		}
		if got := v.Available(); got != (expect != "") {
			t.Errorf("0x%x: unexpected Available()=%v", raw, got)
		}
	}
}
