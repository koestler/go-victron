package veconst

import "math"

// SolarChargerError is a solar charger error code.
type SolarChargerError uint8

const (
	SolarChargerErrorNoError                           SolarChargerError = 0
	SolarChargerErrorBatteryVoltageTooHigh             SolarChargerError = 2
	SolarChargerErrorChargerInternalTemperatureTooHigh SolarChargerError = 17
	SolarChargerErrorChargerExcessiveOutputCurrent     SolarChargerError = 18
	SolarChargerErrorChargerCurrentPolarityReversed    SolarChargerError = 19
	SolarChargerErrorChargerBulkTimeExpired            SolarChargerError = 20
	SolarChargerErrorChargerCurrentSensorIssue         SolarChargerError = 21
	SolarChargerErrorChargerTerminalsOverheated        SolarChargerError = 26
	SolarChargerErrorConverterIssue                    SolarChargerError = 28
	SolarChargerErrorInputVoltageTooHigh               SolarChargerError = 33
	SolarChargerErrorInputExcessiveCurrent             SolarChargerError = 34
	SolarChargerErrorInputShutdownBatteryVoltage       SolarChargerError = 38
	SolarChargerErrorInputShutdownCurrentFlowing       SolarChargerError = 39
	SolarChargerErrorIncompatibleDeviceInTheNetwork    SolarChargerError = 66
	SolarChargerErrorBmsConnectionLost                 SolarChargerError = 67
	SolarChargerErrorNetworkMisconfigured              SolarChargerError = 68
	SolarChargerErrorCalibrationDataLost               SolarChargerError = 116
	SolarChargerErrorIncompatibleFirmware              SolarChargerError = 117
	SolarChargerErrorSettingsDataInvalid               SolarChargerError = 119
	SolarChargerErrorUnknown                           SolarChargerError = 255
)

type SolarChargerErrorFactoryType struct{}

var SolarChargerErrorFactory SolarChargerErrorFactoryType

func (SolarChargerErrorFactoryType) New(v uint8) SolarChargerError { return SolarChargerError(v) }

func (SolarChargerErrorFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return SolarChargerError(v)
}

func (f SolarChargerErrorFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (SolarChargerErrorFactoryType) List() []SolarChargerError {
	return []SolarChargerError{
		SolarChargerErrorNoError,
		SolarChargerErrorBatteryVoltageTooHigh,
		SolarChargerErrorChargerInternalTemperatureTooHigh,
		SolarChargerErrorChargerExcessiveOutputCurrent,
		SolarChargerErrorChargerCurrentPolarityReversed,
		SolarChargerErrorChargerBulkTimeExpired,
		SolarChargerErrorChargerCurrentSensorIssue,
		SolarChargerErrorChargerTerminalsOverheated,
		SolarChargerErrorConverterIssue,
		SolarChargerErrorInputVoltageTooHigh,
		SolarChargerErrorInputExcessiveCurrent,
		SolarChargerErrorInputShutdownBatteryVoltage,
		SolarChargerErrorInputShutdownCurrentFlowing,
		SolarChargerErrorIncompatibleDeviceInTheNetwork,
		SolarChargerErrorBmsConnectionLost,
		SolarChargerErrorNetworkMisconfigured,
		SolarChargerErrorCalibrationDataLost,
		SolarChargerErrorIncompatibleFirmware,
		SolarChargerErrorSettingsDataInvalid,
		SolarChargerErrorUnknown,
	}
}

func (s SolarChargerError) Idx() int {
	return int(s)
}

func (s SolarChargerError) Valid() bool {
	switch s {
	case SolarChargerErrorNoError,
		SolarChargerErrorBatteryVoltageTooHigh,
		SolarChargerErrorChargerInternalTemperatureTooHigh,
		SolarChargerErrorChargerExcessiveOutputCurrent,
		SolarChargerErrorChargerCurrentPolarityReversed,
		SolarChargerErrorChargerBulkTimeExpired,
		SolarChargerErrorChargerCurrentSensorIssue,
		SolarChargerErrorChargerTerminalsOverheated,
		SolarChargerErrorConverterIssue,
		SolarChargerErrorInputVoltageTooHigh,
		SolarChargerErrorInputExcessiveCurrent,
		SolarChargerErrorInputShutdownBatteryVoltage,
		SolarChargerErrorInputShutdownCurrentFlowing,
		SolarChargerErrorIncompatibleDeviceInTheNetwork,
		SolarChargerErrorBmsConnectionLost,
		SolarChargerErrorNetworkMisconfigured,
		SolarChargerErrorCalibrationDataLost,
		SolarChargerErrorIncompatibleFirmware,
		SolarChargerErrorSettingsDataInvalid,
		SolarChargerErrorUnknown:
		return true
	}
	return false
}

func (s SolarChargerError) String() string {
	switch s {
	case SolarChargerErrorNoError:
		return "No error"
	case SolarChargerErrorBatteryVoltageTooHigh:
		return "Battery voltage too high"
	case SolarChargerErrorChargerInternalTemperatureTooHigh:
		return "Charger internal temperature too high"
	case SolarChargerErrorChargerExcessiveOutputCurrent:
		return "Charger excessive output current"
	case SolarChargerErrorChargerCurrentPolarityReversed:
		return "Charger current polarity reversed"
	case SolarChargerErrorChargerBulkTimeExpired:
		return "Charger bulk time expired (when 10 hour bulk time protection active)"
	case SolarChargerErrorChargerCurrentSensorIssue:
		return "Charger current sensor issue (bias not within expected limits during off state)"
	case SolarChargerErrorChargerTerminalsOverheated:
		return "Charger terminals overheated"
	case SolarChargerErrorConverterIssue:
		return "Converter issue (dual converter models, one of the converters is not working)"
	case SolarChargerErrorInputVoltageTooHigh:
		return "Input voltage too high"
	case SolarChargerErrorInputExcessiveCurrent:
		return "Input excessive current"
	case SolarChargerErrorInputShutdownBatteryVoltage:
		return "Input shutdown (due to excessive battery voltage)"
	case SolarChargerErrorInputShutdownCurrentFlowing:
		return "Input shutdown (current flowing while the converter is switched off)"
	case SolarChargerErrorIncompatibleDeviceInTheNetwork:
		return "Incompatible device in the network (for synchronized charging)"
	case SolarChargerErrorBmsConnectionLost:
		return "BMS connection lost"
	case SolarChargerErrorNetworkMisconfigured:
		return "Network misconfigured (e.g. combining ESS with ve.smart networking)"
	case SolarChargerErrorCalibrationDataLost:
		return "Calibration data lost"
	case SolarChargerErrorIncompatibleFirmware:
		return "Incompatible firmware (i.e. not for this model)"
	case SolarChargerErrorSettingsDataInvalid:
		return "Settings data invalid / corrupted (use restore to defaults and set to recover)"
	case SolarChargerErrorUnknown:
		return "Unknown error"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s SolarChargerError) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
