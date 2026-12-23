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
DeviceState		= Off
ChargerError	= No error
BatteryCurrent	= 3.5
BatteryVoltage	= 4.5
ActiveAcIn		= AC in 1
ActiveAcInPower	= 6.5
AcOutPower		= 7.5
PvPower			= 8.5
YieldToday		= 9.5
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
