package registerapi

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidValue    = errors.New("invalid register value")
	ErrInvalidRegister = errors.New("invalid register descriptor") // e.g. a zero value
	ErrInvalidConfig   = errors.New("invalid config")
	ErrInvalidHandler  = fmt.Errorf("%w: ValueHandler contains a nil func", ErrInvalidConfig)

	// ErrDeviceLost is returned when the device stopped answering. It wraps the cause, so errors.Is also matches
	// e.g. vedirect.ErrCommandTimeout or ErrAdvertisementTimeout. It is transient: the consumer may retry.
	ErrDeviceLost           = errors.New("device lost")
	ErrAdvertisementTimeout = errors.New("no advertisement received in time")

	// ErrProductChanged is returned when an identification yields a different product than the known one.
	ErrProductChanged = errors.New("product changed")

	// ErrSourceClosed is returned when the BleMux was closed, i.e. a subscription channel was closed.
	ErrSourceClosed = errors.New("advertisement source closed")
)
