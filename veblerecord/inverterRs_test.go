package veblerecord

import "testing"

func TestInverterRsRecordString(t *testing.T) {
	r := InverterRs{
		BatteryVoltage: 3.5,
		BatteryCurrent: 4.5,
		PvPower:        5.5,
		YieldToday:     6.5,
		AcOutPower:     7.5,
	}

	expected := `
DeviceState    = Off
ChargerError   = No error
BatteryVoltage = 3.50 V
BatteryCurrent = 4.5 A
PvPower        = 6 W
YieldToday     = 6 Wh
AcOutPower     = 8 W
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
