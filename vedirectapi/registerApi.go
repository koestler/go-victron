// Package vedirectapi implements an easy to use api to connect to VE.Direct devices and read their values.
// It utilizes the low level vedirect, veregister and veproduct packages and initiates a connection using the serial package.
package vedirectapi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/koestler/go-victron/veconst"
	"github.com/koestler/go-victron/vedirect"
	"github.com/koestler/go-victron/veproduct"
	"github.com/koestler/go-victron/veregister"
)

var ErrInvalidValue = errors.New("invalid register value")

// ErrInvalidRegister is returned when a register descriptor is incomplete, e.g. a zero value.
var ErrInvalidRegister = errors.New("invalid register descriptor")

// RegisterApi is the main struct for the VE.Direct serial protocol api. It allows to communicate with the device
// by reading the device ID, using it to get the list of available registers, and then allowing them to be read.
type RegisterApi struct {
	ioPort    vedirect.IOPort
	Vd        *vedirect.Vedirect
	Product   veproduct.Product
	Registers veregister.RegisterList
}

// NewRegisterApi creates a new RegisterApi instance and tries to connect to the device:
// - sends a ping
// - gets the device id and uses it to get the product type
// - gets the register list for the product type
// The supplied port is closed if initialization fails. Defer RegisterApi.Close() after successful initialization.
// Initialization is aborted when ctx is done.
func NewRegisterApi(ctx context.Context, ioPort vedirect.IOPort, vdConfig vedirect.Config) (_ *RegisterApi, retErr error) {
	defer func() {
		if retErr == nil {
			return
		}
		if err := ioPort.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("closing port after initialization failed: %w", err))
		}
	}()

	sa := RegisterApi{
		ioPort: ioPort,
	}

	if vd, err := vedirect.NewVedirect(sa.ioPort, vdConfig); err != nil {
		return nil, fmt.Errorf("cannot create vedirect: %w", err)
	} else {
		sa.Vd = vd
	}

	// send ping
	if err := sa.Vd.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping failed: %w", err)
	}

	// get deviceId
	if deviceId, err := sa.Vd.GetDeviceId(ctx); err != nil {
		return nil, fmt.Errorf("cannot get DeviceId: %w", err)
	} else {
		// get Product
		sa.Product = veproduct.Product(deviceId)
		if !sa.Product.Exists() {
			return nil, fmt.Errorf("unknown product id 0x%X", deviceId)
		}
	}

	// get register list
	if rl, err := veregister.GetRegisterListByProduct(sa.Product); err != nil {
		return nil, fmt.Errorf("cannot get register list: %w", err)
	} else {
		sa.Registers = rl
	}

	return &sa, nil
}

// Close closes the underlying serial port.
func (sa *RegisterApi) Close() error {
	return sa.ioPort.Close()
}

// ReadNumberRegister fetches a single number register and converts it to a float64.
// When the device reports the register as "not available" (all bits set for unsigned numbers, the maximum positive
// value for signed numbers), NaN is returned.
func (sa *RegisterApi) ReadNumberRegister(ctx context.Context, r veregister.NumberRegisterStruct) (value float64, err error) {
	if r.Factor() == 0 {
		return 0, fmt.Errorf("number register '%s' (0x%04X): %w: factor is zero", r.Name(), r.Address(), ErrInvalidRegister)
	}

	var na bool
	if r.Signed() {
		var intValue int64
		intValue, na, err = sa.Vd.GetIntNA(ctx, r.Address())
		value = float64(intValue)
	} else {
		var intValue uint64
		intValue, na, err = sa.Vd.GetUintNA(ctx, r.Address())
		value = float64(intValue)
	}

	if err != nil {
		return 0.0, fmt.Errorf("fetching number register '%s' failed: %w", r.Name(), err)
	}

	if na {
		return math.NaN(), nil
	}

	value = value/float64(r.Factor()) + r.Offset()
	return
}

// ReadTextRegister fetches a single text register.
func (sa *RegisterApi) ReadTextRegister(ctx context.Context, r veregister.TextRegisterStruct) (value string, err error) {
	value, err = sa.Vd.GetString(ctx, r.Address())

	if err != nil {
		return "", fmt.Errorf("fetching text register '%s' failed: %w", r.Name(), err)
	}

	value = strings.TrimSpace(value) // various devices have trailing spaces in their text registers
	return
}

// ReadEnumRegister fetches a single enum register and decodes the enum to enum index and enum value.
func (sa *RegisterApi) ReadEnumRegister(ctx context.Context, r veregister.EnumRegisterStruct) (veconst.Enum, error) {
	intValue, err := sa.Vd.GetUint(ctx, r.Address())

	if err != nil {
		return nil, fmt.Errorf("fetching enum register '%s' failed: %w", r.Name(), err)
	}

	e := r.Factory().NewEnum(int(intValue))

	if !e.Valid() {
		return nil, fmt.Errorf("decoding enum register '%s' (0x%04X) failed: %w: raw value 0x%X", r.Name(), r.Address(), ErrInvalidValue, intValue)
	}
	return e, nil
}

// ReadFieldListRegister fetches a single field list register and decodes the field list to a map of field name to field value.
func (sa *RegisterApi) ReadFieldListRegister(ctx context.Context, r veregister.FieldListRegisterStruct) (veconst.EnumSet, error) {
	intValue, err := sa.Vd.GetUint(ctx, r.Address())

	if err != nil {
		return nil, fmt.Errorf("fetching field list register '%s' failed: %w", r.Name(), err)
	}

	fl := r.Factory().NewFieldList(uint(intValue))

	if !fl.Valid() {
		return nil, fmt.Errorf("decoding field list register '%s' (0x%04X) failed: %w: raw value 0x%X", r.Name(), r.Address(), ErrInvalidValue, intValue)
	}
	return fl, nil
}

// ReadAllRegisters fetches all available registers and returns them as a RegisterValues struct.
func (sa *RegisterApi) ReadAllRegisters(ctx context.Context) (RegisterValues, error) {
	return sa.ReadRegisterList(ctx, sa.Registers)
}

// ReadRegisterList fetches all registers from the given list and returns them as a RegisterValues struct.
// When an error occurs, fetching is aborted and the error is returned.
func (sa *RegisterApi) ReadRegisterList(
	ctx context.Context,
	rl veregister.RegisterList,
) (rv RegisterValues, err error) {
	rv = RegisterValues{
		NumberValues:    make(map[string]NumberRegisterValue, len(rl.NumberRegisters)),
		TextValues:      make(map[string]TextRegisterValue, len(rl.TextRegisters)),
		EnumValues:      make(map[string]EnumRegisterValue, len(rl.EnumRegisters)),
		FieldListValues: make(map[string]FieldListValue, len(rl.FieldListRegisters)),
	}

	err = sa.StreamRegisterList(
		ctx, rl, ValueHandler{
			Number: func(v NumberRegisterValue) {
				rv.NumberValues[v.Name()] = v
			},
			Text: func(v TextRegisterValue) {
				rv.TextValues[v.Name()] = v
			},
			Enum: func(v EnumRegisterValue) {
				rv.EnumValues[v.Name()] = v
			},
			FieldList: func(v FieldListValue) {
				rv.FieldListValues[v.Name()] = v
			},
		})

	return
}

// ValueHandler is a container for handlers for number, text, enum and field list registers values.
// This is made such that new register types can be added without breaking the api.
type ValueHandler struct {
	Number    func(v NumberRegisterValue)
	Text      func(v TextRegisterValue)
	Enum      func(v EnumRegisterValue)
	FieldList func(v FieldListValue)
}

// StreamRegisterList fetches all registers from the given list and calls the given handlers for each register.
// When an error occurs, fetching is aborted and the error is returned.
// This is useful since fetching all registers of a device can take up to a second. This way, you can start processing
// the values as soon as they are available.
// Cancellation of ctx is also honored while a register is being read. A value that was read successfully is still
// delivered to its handler, but the context's cause (e.g. context.Canceled or context.DeadlineExceeded) is returned
// whenever ctx is done before StreamRegisterList returns.
func (sa *RegisterApi) StreamRegisterList(
	ctx context.Context,
	rl veregister.RegisterList,
	handlers ValueHandler,
) error {
	if handlers.Number != nil {
		for _, r := range rl.NumberRegisters {
			if err := context.Cause(ctx); err != nil {
				return err
			}
			v, err := sa.ReadNumberRegister(ctx, r)
			if err != nil {
				return err
			}
			handlers.Number(NumberRegisterValue{
				NumberRegisterStruct: r,
				value:                v,
			})
		}
	}

	if handlers.Text != nil {
		for _, r := range rl.TextRegisters {
			if err := context.Cause(ctx); err != nil {
				return err
			}
			v, err := sa.ReadTextRegister(ctx, r)
			if err != nil {
				return err
			}
			handlers.Text(TextRegisterValue{
				TextRegisterStruct: r,
				value:              v,
			})
		}
	}

	if handlers.Enum != nil {
		for _, r := range rl.EnumRegisters {
			if err := context.Cause(ctx); err != nil {
				return err
			}
			v, err := sa.ReadEnumRegister(ctx, r)
			if err != nil {
				return err
			}
			handlers.Enum(EnumRegisterValue{
				EnumRegisterStruct: r,
				value:              v,
			})
		}
	}

	if handlers.FieldList != nil {
		for _, r := range rl.FieldListRegisters {
			if err := context.Cause(ctx); err != nil {
				return err
			}
			v, err := sa.ReadFieldListRegister(ctx, r)
			if err != nil {
				return err
			}
			handlers.FieldList(FieldListValue{
				FieldListRegisterStruct: r,
				value:                   v,
			})
		}
	}

	return context.Cause(ctx)
}
