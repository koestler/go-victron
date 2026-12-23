package veblerecord

import "testing"

func TestLynxSmartBmsString(t *testing.T) {
	r := LynxSmartBms{
		Error:          1,
		TTG:            2.5,
		BatteryVoltage: 3.5,
		BatteryCurrent: 4.5,
		IoStatus:       5,
		WarningsAlarms: 6,
		SOC:            7.5,
		ConsumedAh:     8.5,
		Temperature:    9.5,
	}

	expected := `
Error          = 1
TTG            = 2 s
BatteryVoltage = 3.50 V
BatteryCurrent = 4.5 A
IoStatus       = 5
WarningsAlarms = 6
SOC            = 7.5 %
ConsumedAh     = 8.5 Ah
Temperature    = 10 °C
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
