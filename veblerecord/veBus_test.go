package veblerecord

import "testing"

func TestVeBusRecordString(t *testing.T) {
	r := VeBus{
		VeBusError:      2,
		BatteryCurrent:  3.5,
		BatteryVoltage:  4.5,
		ActiveAcInPower: 6.5,
		AcOutPower:      7.5,
		Temperature:     9.5,
		SOC:             10.5,
	}

	expected := `
DeviceState     = Off
VeBusError      = 2
BatteryCurrent  = 3.5 A
BatteryVoltage  = 4.50 V
ActiveAcIn      = AC in 1
ActiveAcInPower = 6 W
AcOutPower      = 8 W
Alarm           = No Alarm
Temperature     = 10 °C
SOC             = 10 %
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
