package veblerecord

import "testing"

func TestInverterRecordString(t *testing.T) {
	r := Inverter{
		BatteryVoltage:  3.5,
		AcApparentPower: 4.5,
		AcVoltage:       5.5,
		AcCurrent:       6.5,
	}

	expected := `
DeviceState     = Off
AlarmReason     = 0
BatteryVoltage  = 3.50 V
AcApparentPower = 4 VA
AcVoltage       = 5.50 V
AcCurrent       = 6.5 A
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
