package veconst

// compile-time checks that all types implement the interfaces of this package
var (
	_ Enum = BleRecordType(0)
	_ Enum = BmvAuxMode(0)
	_ Enum = BooleanDisabledEnabled(0)
	_ Enum = BooleanFalseTrue(0)
	_ Enum = BooleanInactiveActive(0)
	_ Enum = BooleanNoYes(0)
	_ Enum = BooleanOffOn(0)
	_ Enum = DcDcConverterError(0)
	_ Enum = DcDcConverterState(0)
	_ Enum = DcEnergyMeterAuxMode(0)
	_ Enum = InverterFrequency(0)
	_ Enum = InverterMode(0)
	_ Enum = InverterOffReason(0)
	_ Enum = InverterState(0)
	_ Enum = InverterWarningReason(0)
	_ Enum = MultiRsActiveInput(0)
	_ Enum = SolarChargerBatteryType(0)
	_ Enum = SolarChargerBatteryVoltage(0)
	_ Enum = SolarChargerDeviceMode(0)
	_ Enum = SolarChargerError(0)
	_ Enum = SolarChargerState(0)
	_ Enum = SolarChargerTrackerMode(0)
	_ Enum = SolarOffReason(0)
	_ Enum = VeBusAlarm(0)

	_ EnumSet = InverterOffReasons(0)
	_ EnumSet = InverterWarningReasons(0)
	_ EnumSet = SolarOffReasons(0)

	_ EnumFactory = BleRecordTypeFactoryType{}
	_ EnumFactory = BmvAuxModeFactoryType{}
	_ EnumFactory = BooleanDisabledEnabledFactoryType{}
	_ EnumFactory = BooleanFalseTrueFactoryType{}
	_ EnumFactory = BooleanInactiveActiveFactoryType{}
	_ EnumFactory = BooleanNoYesFactoryType{}
	_ EnumFactory = BooleanOffOnFactoryType{}
	_ EnumFactory = DcDcConverterErrorFactoryType{}
	_ EnumFactory = DcDcConverterStateFactoryType{}
	_ EnumFactory = DcEnergyMeterAuxModeFactoryType{}
	_ EnumFactory = InverterFrequencyFactoryType{}
	_ EnumFactory = InverterModeFactoryType{}
	_ EnumFactory = InverterStateFactoryType{}
	_ EnumFactory = MultiRsActiveInputFactoryType{}
	_ EnumFactory = SolarChargerBatteryTypeFactoryType{}
	_ EnumFactory = SolarChargerBatteryVoltageFactoryType{}
	_ EnumFactory = SolarChargerDeviceModeFactoryType{}
	_ EnumFactory = SolarChargerErrorFactoryType{}
	_ EnumFactory = SolarChargerStateFactoryType{}
	_ EnumFactory = SolarChargerTrackerModeFactoryType{}
	_ EnumFactory = VeBusAlarmFactoryType{}

	_ EnumSetFactory = InverterOffReasonsFactoryType{}
	_ EnumSetFactory = InverterWarningReasonsFactoryType{}
	_ EnumSetFactory = SolarOffReasonsFactoryType{}

	_ Factory[BleRecordType]              = BleRecordTypeFactoryType{}
	_ Factory[BmvAuxMode]                 = BmvAuxModeFactoryType{}
	_ Factory[BooleanDisabledEnabled]     = BooleanDisabledEnabledFactoryType{}
	_ Factory[BooleanFalseTrue]           = BooleanFalseTrueFactoryType{}
	_ Factory[BooleanInactiveActive]      = BooleanInactiveActiveFactoryType{}
	_ Factory[BooleanNoYes]               = BooleanNoYesFactoryType{}
	_ Factory[BooleanOffOn]               = BooleanOffOnFactoryType{}
	_ Factory[DcDcConverterError]         = DcDcConverterErrorFactoryType{}
	_ Factory[DcDcConverterState]         = DcDcConverterStateFactoryType{}
	_ Factory[DcEnergyMeterAuxMode]       = DcEnergyMeterAuxModeFactoryType{}
	_ Factory[InverterFrequency]          = InverterFrequencyFactoryType{}
	_ Factory[InverterMode]               = InverterModeFactoryType{}
	_ Factory[InverterOffReason]          = InverterOffReasonsFactoryType{}
	_ Factory[InverterState]              = InverterStateFactoryType{}
	_ Factory[InverterWarningReason]      = InverterWarningReasonsFactoryType{}
	_ Factory[MultiRsActiveInput]         = MultiRsActiveInputFactoryType{}
	_ Factory[SolarChargerBatteryType]    = SolarChargerBatteryTypeFactoryType{}
	_ Factory[SolarChargerBatteryVoltage] = SolarChargerBatteryVoltageFactoryType{}
	_ Factory[SolarChargerDeviceMode]     = SolarChargerDeviceModeFactoryType{}
	_ Factory[SolarChargerError]          = SolarChargerErrorFactoryType{}
	_ Factory[SolarChargerState]          = SolarChargerStateFactoryType{}
	_ Factory[SolarChargerTrackerMode]    = SolarChargerTrackerModeFactoryType{}
	_ Factory[SolarOffReason]             = SolarOffReasonsFactoryType{}
	_ Factory[VeBusAlarm]                 = VeBusAlarmFactoryType{}
)
