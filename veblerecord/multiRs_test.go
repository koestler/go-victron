package veblerecord

import "testing"

func TestMultiRsRecordString(t *testing.T) {
	r := MultiRs{
		BatteryCurrent:  3.5,
		BatteryVoltage:  4.5,
		ActiveAcInPower: 6.5,
		AcOutPower:      7.5,
		PvPower:         8.5,
		YieldToday:      9.5,
	}

	expected := `
DeviceState     = Off
ChargerError    = No error
BatteryCurrent  = 3.5 A
BatteryVoltage  = 4.50 V
ActiveAcIn      = AC in 1
ActiveAcInPower = 6 W
AcOutPower      = 8 W
PvPower         = 8 W
YieldToday      = 10 Wh
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
