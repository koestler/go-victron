package veconst

import "math"

type DcDcConverterError uint8

const (
	DcDcConverterErrorNoError                           DcDcConverterError = 0
	DcDcConverterErrorBatteryVoltageTooHigh             DcDcConverterError = 2
	DcDcConverterErrorChargerInternalTemperatureTooHigh DcDcConverterError = 17
	DcDcConverterErrorChargerExcessiveOutputCurrent     DcDcConverterError = 18
	DcDcConverterErrorChargerCurrentPolarityReversed    DcDcConverterError = 19
	DcDcConverterErrorChargerBulkTimeExpired            DcDcConverterError = 20
	DcDcConverterErrorChargerCurrentSensorIssue         DcDcConverterError = 21
	DcDcConverterErrorChargerTerminalsOverheated        DcDcConverterError = 26
	DcDcConverterErrorConverterIssue                    DcDcConverterError = 28
	DcDcConverterErrorInputVoltageTooHigh               DcDcConverterError = 33
	DcDcConverterErrorInputExcessiveCurrent             DcDcConverterError = 34
	DcDcConverterErrorInputShutdownBatteryVoltage       DcDcConverterError = 38
	DcDcConverterErrorInputShutdownCurrentFlowing       DcDcConverterError = 39
	DcDcConverterErrorIncompatibleDeviceInTheNetwork    DcDcConverterError = 66
	DcDcConverterErrorBmsConnectionLost                 DcDcConverterError = 67
	DcDcConverterErrorNetworkMisconfigured              DcDcConverterError = 68
	DcDcConverterErrorCalibrationDataLost               DcDcConverterError = 116
	DcDcConverterErrorIncompatibleFirmware              DcDcConverterError = 117
	DcDcConverterErrorSettingsDataInvalid               DcDcConverterError = 119
	DcDcConverterErrorUnknown                           DcDcConverterError = 255
)

type DcDcConverterErrorFactoryType struct{}

var DcDcConverterErrorFactory DcDcConverterErrorFactoryType

func (DcDcConverterErrorFactoryType) New(v uint8) DcDcConverterError { return DcDcConverterError(v) }

func (DcDcConverterErrorFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return DcDcConverterError(v)
}

func (f DcDcConverterErrorFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (DcDcConverterErrorFactoryType) List() []DcDcConverterError {
	return []DcDcConverterError{
		DcDcConverterErrorNoError,
		DcDcConverterErrorBatteryVoltageTooHigh,
		DcDcConverterErrorChargerInternalTemperatureTooHigh,
		DcDcConverterErrorChargerExcessiveOutputCurrent,
		DcDcConverterErrorChargerCurrentPolarityReversed,
		DcDcConverterErrorChargerBulkTimeExpired,
		DcDcConverterErrorChargerCurrentSensorIssue,
		DcDcConverterErrorChargerTerminalsOverheated,
		DcDcConverterErrorConverterIssue,
		DcDcConverterErrorInputVoltageTooHigh,
		DcDcConverterErrorInputExcessiveCurrent,
		DcDcConverterErrorInputShutdownBatteryVoltage,
		DcDcConverterErrorInputShutdownCurrentFlowing,
		DcDcConverterErrorIncompatibleDeviceInTheNetwork,
		DcDcConverterErrorBmsConnectionLost,
		DcDcConverterErrorNetworkMisconfigured,
		DcDcConverterErrorCalibrationDataLost,
		DcDcConverterErrorIncompatibleFirmware,
		DcDcConverterErrorSettingsDataInvalid,
		DcDcConverterErrorUnknown,
	}
}

func (s DcDcConverterError) Idx() int {
	return int(s)
}

func (s DcDcConverterError) Valid() bool {
	switch s {
	case DcDcConverterErrorNoError,
		DcDcConverterErrorBatteryVoltageTooHigh,
		DcDcConverterErrorChargerInternalTemperatureTooHigh,
		DcDcConverterErrorChargerExcessiveOutputCurrent,
		DcDcConverterErrorChargerCurrentPolarityReversed,
		DcDcConverterErrorChargerBulkTimeExpired,
		DcDcConverterErrorChargerCurrentSensorIssue,
		DcDcConverterErrorChargerTerminalsOverheated,
		DcDcConverterErrorConverterIssue,
		DcDcConverterErrorInputVoltageTooHigh,
		DcDcConverterErrorInputExcessiveCurrent,
		DcDcConverterErrorInputShutdownBatteryVoltage,
		DcDcConverterErrorInputShutdownCurrentFlowing,
		DcDcConverterErrorIncompatibleDeviceInTheNetwork,
		DcDcConverterErrorBmsConnectionLost,
		DcDcConverterErrorNetworkMisconfigured,
		DcDcConverterErrorCalibrationDataLost,
		DcDcConverterErrorIncompatibleFirmware,
		DcDcConverterErrorSettingsDataInvalid,
		DcDcConverterErrorUnknown:
		return true
	}
	return false
}

func (s DcDcConverterError) String() string {
	switch s {
	case DcDcConverterErrorNoError:
		return "No error"
	case DcDcConverterErrorBatteryVoltageTooHigh:
		return "Battery voltage too high"
	case DcDcConverterErrorChargerInternalTemperatureTooHigh:
		return "Charger internal temperature too high"
	case DcDcConverterErrorChargerExcessiveOutputCurrent:
		return "Charger excessive output current"
	case DcDcConverterErrorChargerCurrentPolarityReversed:
		return "Charger current polarity reversed"
	case DcDcConverterErrorChargerBulkTimeExpired:
		return "Charger bulk time expired (when 10 hour bulk time protection active)"
	case DcDcConverterErrorChargerCurrentSensorIssue:
		return "Charger current sensor issue (bias not within expected limits during off state)"
	case DcDcConverterErrorChargerTerminalsOverheated:
		return "Charger terminals overheated"
	case DcDcConverterErrorConverterIssue:
		return "Converter issue (dual converter models, one of the converters is not working)"
	case DcDcConverterErrorInputVoltageTooHigh:
		return "Input voltage too high"
	case DcDcConverterErrorInputExcessiveCurrent:
		return "Input excessive current"
	case DcDcConverterErrorInputShutdownBatteryVoltage:
		return "Input shutdown (due to excessive battery voltage)"
	case DcDcConverterErrorInputShutdownCurrentFlowing:
		return "Input shutdown (current flowing while the converter is switched off)"
	case DcDcConverterErrorIncompatibleDeviceInTheNetwork:
		return "Incompatible device in the network (for synchronized charging)"
	case DcDcConverterErrorBmsConnectionLost:
		return "BMS connection lost"
	case DcDcConverterErrorNetworkMisconfigured:
		return "Network misconfigured (e.g. combining ESS with ve.smart networking)"
	case DcDcConverterErrorCalibrationDataLost:
		return "Calibration data lost"
	case DcDcConverterErrorIncompatibleFirmware:
		return "Incompatible firmware (i.e. not for this model)"
	case DcDcConverterErrorSettingsDataInvalid:
		return "Settings data invalid / corrupted (use restore to defaults and set to recover)"
	case DcDcConverterErrorUnknown:
		return "Unknown error"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s DcDcConverterError) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
