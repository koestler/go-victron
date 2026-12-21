package veregister

import "github.com/koestler/go-victron/veconst"

// AppendBleInverterRs appends the registers of the BLE Inverter RS record.
// Names, units and categories are aligned to the VE.Direct registers of the same quantity.
func AppendBleInverterRs(rl *RegisterList) {
	rl.AppendNumberRegisterStruct(
		newNumberRegisterStruct(
			"Essential",
			"CurrentHighRes",
			"Current",
			1,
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
			"MainVoltage",
			"Main voltage",
			2,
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
			"YieldToday",
			"Yield today",
			3,
			0,
			false,
			false,
			false,
			1000,
			0,
			"kWh",
		),
		newNumberRegisterStruct(
			"Essential",
			"PanelPower",
			"Panel power",
			0,
			0,
			false,
			false,
			false,
			1,
			0,
			"W",
		),
		newNumberRegisterStruct(
			"Essential",
			"AcOutPower",
			"AC out power",
			5,
			0,
			false,
			false,
			false,
			1,
			0,
			"W",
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
		newEnumRegisterStruct(
			"Generic",
			"ChargerErrorCode",
			"Charger error",
			402,
			0,
			false,
			false,
			veconst.SolarChargerErrorFactory,
		),
	)
}
