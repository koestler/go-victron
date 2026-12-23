package veblerecord

import "testing"

func TestDcEnergyMeterRecordString(t *testing.T) {
	r := DcEnergyMeter{
		BmvMonitorMode: 1,
		BatteryVoltage: 2.5,
		AlarmReason:    3,
		AuxVoltage:     4.5,
		Temperature:    5.5,
		BatteryCurrent: 7.5,
	}

	expected := `
BmvMonitorMode = 1
BatteryVoltage = 2.50 V
AlarmReason    = 3
AuxVoltage     = 4.50 V
Temperature    = 5.50 K
AuxMode        = Aux voltage
BatteryCurrent = 7.500 A
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
