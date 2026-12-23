package veblerecord

import "testing"

func TestDcEnergyMeterRecordString(t *testing.T) {
	r := DcEnergyMeterRecord{
		BmvMonitorMode: 1,
		BatteryVoltage: 2.5,
		AlarmReason:    3,
		AuxVoltage:     4.5,
		Temperature:    5.5,
		BatteryCurrent: 7.5,
	}

	expected := `BmvMonitorMode	= 1
BatteryVoltage	= 2.5
AlarmReason	= 3
AuxVoltage	= 4.5
Temperature	= 5.5
AuxMode		= Aux voltage
BatteryCurrent	= 7.5
`

	if got := r.String(); got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
