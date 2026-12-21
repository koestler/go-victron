package veregister

import "github.com/koestler/go-victron/veconst"

// AppendBleDcDcConverter appends the registers of the BLE DC/DC converter record.
// Names, units and categories are aligned to the VE.Direct registers of the same quantity.
func AppendBleDcDcConverter(rl *RegisterList) {
	rl.AppendNumberRegisterStruct(
		newNumberRegisterStruct(
			"Essential",
			"InputVoltage",
			"Input voltage",
			0,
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
			"OutputVoltage",
			"Output voltage",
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
			"Operation",
			"OffReason",
			"Off reason",
			200,
			0,
			false,
			false,
			false,
			1,
			0,
			"",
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
			veconst.DcDcConverterStateFactory,
		),
		newEnumRegisterStruct(
			"Generic",
			"ChargerErrorCode",
			"Charger error",
			402,
			0,
			false,
			false,
			veconst.DcDcConverterErrorFactory,
		),
	)
}
