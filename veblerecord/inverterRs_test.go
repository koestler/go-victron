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
DeviceState		= Off
ChargerError	= No error
BatteryVoltage	= 3.5
BatteryCurrent	= 4.5
PvPower			= 5.5
YieldToday		= 6.5
AcOutPower		= 7.5
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
