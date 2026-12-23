package veblerecord

import "testing"

func TestAcChargerRecordString(t *testing.T) {
	r := AcCharger{
		BatteryVoltage1: 3.5,
		BatteryCurrent1: 4.5,
		BatteryVoltage2: 5.5,
		BatteryCurrent2: 6.5,
		BatteryVoltage3: 7.5,
		BatteryCurrent3: 8.5,
		Temperature:     9.5,
		AcCurrent:       10.5,
	}

	expected := `
DeviceState     = Not charging
ChargerError    = No error
BatteryVoltage1 = 3.50 V
BatteryCurrent1 = 4.5 A
BatteryVoltage2 = 5.50 V
BatteryCurrent2 = 6.5 A
BatteryVoltage3 = 7.50 V
BatteryCurrent3 = 8.5 A
Temperature     = 10 °C
AcCurrent       = 10.5 A
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
