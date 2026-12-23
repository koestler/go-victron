package veblerecord

import "testing"

func TestSmartBatteryProtectRecordString(t *testing.T) {
	r := SmartBatteryProtect{
		DeviceState:   1,
		OutputState:   2,
		ErrorCode:     3,
		AlarmReason:   4,
		WarningReason: 5,
		InputVoltage:  6.5,
		OutputVoltage: 7.5,
		OffReason:     8,
	}

	expected := `
DeviceState   = 1
OutputState   = 2
ErrorCode     = 3
AlarmReason   = 4
WarningReason = 5
InputVoltage  = 6.50 V
OutputVoltage = 7.50 V
OffReason     = 8
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
