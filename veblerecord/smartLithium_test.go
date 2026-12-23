package veblerecord

import "testing"

func TestSmartLithiumRecordString(t *testing.T) {
	r := SmartLithium{
		BmvFlags:           1,
		SmartLithiumError:  2,
		Cell1:              3.5,
		Cell2:              4.5,
		Cell3:              5.5,
		Cell4:              6.5,
		Cell5:              7.5,
		Cell6:              8.5,
		Cell7:              9.5,
		Cell8:              10.5,
		BatteryVoltage:     11.5,
		BalancerStatus:     12,
		BatteryTemperature: 13.5,
	}

	expected := `
BmvFlags			= 1
SmartLithiumError	= 2
Cell1				= 3.5
Cell2				= 4.5
Cell3				= 5.5
Cell4				= 6.5
Cell5				= 7.5
Cell6				= 8.5
Cell7				= 9.5
Cell8				= 10.5
BatteryVoltage		= 11.5
BalancerStatus		= 12
BatteryTemperature	= 13.5
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
