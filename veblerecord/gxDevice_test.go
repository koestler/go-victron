package veblerecord

import "testing"

func TestGxDeviceRecordString(t *testing.T) {
	r := GxDevice{
		BatteryVoltage: 1.5,
		PvPower:        2.5,
		SOC:            3.5,
		BatteryPower:   4.5,
		DcPower:        5.5,
	}

	expected := `
BatteryVoltage = 1.50 V
PvPower        = 2 W
SOC            = 4 %
BatteryPower   = 4 W
DcPower        = 6 W
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
