package vedirect

import (
	"errors"
	"fmt"
)

// Errors for VeCommand, GetUInt, GetInt, GetString
var (
	ErrUnknownId        = errors.New("device responded with Unknown Id")
	ErrorNotSupported   = errors.New("device responded with Not Supported")
	ErrorParameterError = errors.New("device responded with Parameter Error")
	ErrUnknownFlag      = errors.New("device responded with an unknown flag")
	ErrProtocol         = errors.New("malformed VE.Direct response")
	ErrCommandTimeout   = errors.New("VE.Direct Command timed out")

	// ErrInvalidRegisterData is returned if a successfully received register value cannot be decoded (e.g. unsupported
	// integer length). It wraps ErrProtocol but, unlike other protocol errors, retrying the command cannot fix it.
	ErrInvalidRegisterData = fmt.Errorf("%w: invalid register data", ErrProtocol)
)

func responseError(flag VeResponseFlag) error {
	switch flag {
	case VeResponseFlagUnknownId:
		return ErrUnknownId
	case VeResponseFlagNotSupported:
		return ErrorNotSupported
	case VeResponseFlagParameterError:
		return ErrorParameterError
	case VeResponseFlagOk:
		return nil
	default:
		return fmt.Errorf("%w: 0x%02X", ErrUnknownFlag, byte(flag))
	}
}
