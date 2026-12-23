package veblerecord

import "testing"

func TestGxDeviceRecordString(t *testing.T) {
	r := GxDeviceRecord{
		BatteryVoltage: 1.5,
		PvPower:        2.5,
		SOC:            3.5,
		BatteryPower:   4.5,
		DcPower:        5.5,
	}

	expected := `BatteryVoltage	= 1.5
PvPower		= 2.5
SOC		= 3.5
BatteryPower	= 4.5
DcPower		= 5.5
`

	if got := r.String(); got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
