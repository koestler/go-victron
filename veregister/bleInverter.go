package veregister

import "github.com/koestler/go-victron/veconst"

// AppendBleInverter appends the registers of the BLE inverter record.
// Names, units and categories are aligned to the VE.Direct registers of the same quantity.
func AppendBleInverter(rl *RegisterList) {
	rl.AppendNumberRegisterStruct(
		newNumberRegisterStruct(
			"Essential",
			"AcOutApparentPower",
			"AC Output Apparent Power",
			0,
			0,
			false,
			false,
			false,
			1,
			0,
			"VA",
		),
		newNumberRegisterStruct(
			"Essential",
			"AcOutVoltage",
			"AC Output Voltage",
			1,
			0,
			false,
			false,
			true,
			1,
			0,
			"V",
		),
		newNumberRegisterStruct(
			"Essential",
			"AcOutCurrent",
			"AC Output Current",
			2,
			0,
			false,
			false,
			true,
			1,
			0,
			"A",
		),
		newNumberRegisterStruct(
			"Essential",
			"DcChannel1Voltage",
			"Input Battery Voltage",
			3,
			0,
			false,
			false,
			true,
			1,
			0,
			"V",
		),
	)
	rl.AppendEnumRegisterStruct(
		newEnumRegisterStruct(
			"Essential",
			"DeviceState",
			"Device state",
			10,
			0,
			false,
			false,
			veconst.InverterStateFactory,
		),
	)
	rl.AppendFieldListRegisterStruct(
		newFieldListRegisterStruct(
			"Operation",
			"AlarmReason",
			"Alarm reasons",
			211,
			0,
			false,
			false,
			veconst.InverterWarningReasonFactory,
		),
	)
}
