package veregister

import "github.com/koestler/go-victron/veconst"

// AppendBleSolarCharger appends the registers of the BLE solar charger record.
// Names, units and categories are aligned to the VE.Direct solar charger registers.
func AppendBleSolarCharger(rl *RegisterList) {
	rl.AppendNumberRegisterStruct(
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
			"ChargerCurrent",
			"Charger current",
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
			"ChargerVoltage",
			"Charger voltage",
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
			"LoadCurrent",
			"Load current",
			10,
			0,
			false,
			false,
			false,
			1,
			0,
			"A",
		),
	)
	rl.AppendEnumRegisterStruct(
		newEnumRegisterStruct(
			"Essential",
			"State",
			"Device state",
			6,
			0,
			false,
			false,
			veconst.SolarChargerStateFactory,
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
