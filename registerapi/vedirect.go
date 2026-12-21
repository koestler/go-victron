package registerapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/koestler/go-victron/veconst"
	"github.com/koestler/go-victron/vedirect"
	"github.com/koestler/go-victron/veproduct"
	"github.com/koestler/go-victron/veregister"
)

var _ Device = (*VedirectDevice)(nil)

// VedirectDevice polls the registers of a VE.Direct device. See Device for the shared semantics.
type VedirectDevice struct {
	cfg VedirectConfig
	vd  *vedirect.Vedirect

	known     bool // a product was identified and no error was returned since
	product   veproduct.Product
	registers veregister.RegisterList

	// broken holds the addresses of registers whose last read failed with a recoverable error, so that a register
	// which keeps failing is reported once instead of on every poll cycle.
	broken map[uint16]struct{}
}

// NewVedirect validates the config and stores the port. It performs no I/O and never closes the port.
func NewVedirect(cfg VedirectConfig, port vedirect.IOPort) (*VedirectDevice, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	vd, err := vedirect.NewVedirect(port, cfg.Vedirect)
	if err != nil {
		return nil, fmt.Errorf("cannot create vedirect: %w", err)
	}
	return &VedirectDevice{
		cfg:    cfg,
		vd:     vd,
		broken: make(map[uint16]struct{}),
	}, nil
}

func (d *VedirectDevice) Ping(ctx context.Context) (p veproduct.Product, err error) {
	defer d.forgetOnError(&err)
	return d.identify(ctx, true)
}

func (d *VedirectDevice) FetchAll(ctx context.Context) (rv RegisterValues, err error) {
	defer d.forgetOnError(&err)

	if _, err = d.identify(ctx, !d.known); err != nil {
		return
	}

	rv = RegisterValues{
		NumberValues:    make(map[string]NumberRegisterValue, len(d.registers.NumberRegisters)),
		TextValues:      make(map[string]TextRegisterValue, len(d.registers.TextRegisters)),
		EnumValues:      make(map[string]EnumRegisterValue, len(d.registers.EnumRegisters)),
		FieldListValues: make(map[string]FieldListValue, len(d.registers.FieldListRegisters)),
	}
	err = d.poll(ctx, ValueHandler{
		Number:    func(v NumberRegisterValue) { rv.NumberValues[v.Name()] = v },
		Text:      func(v TextRegisterValue) { rv.TextValues[v.Name()] = v },
		Enum:      func(v EnumRegisterValue) { rv.EnumValues[v.Name()] = v },
		FieldList: func(v FieldListValue) { rv.FieldListValues[v.Name()] = v },
	}, true)
	return
}

func (d *VedirectDevice) Stream(ctx context.Context, h ValueHandler) (err error) {
	if err = h.validate(); err != nil {
		return
	}
	defer d.forgetOnError(&err)

	ticker := time.NewTicker(d.cfg.PollInterval)
	defer ticker.Stop()

	for first := true; ; first = false {
		if _, err = d.identify(ctx, !d.known); err != nil {
			return
		}
		if err = d.poll(ctx, h, first); err != nil {
			return
		}

		select {
		case <-ticker.C:
			// The cycle took at least PollInterval: start the next one immediately, but keep the spacing afterwards.
			ticker.Reset(d.cfg.PollInterval)
		default:
			select {
			case <-ctx.Done():
				return context.Cause(ctx)
			case <-ticker.C:
			}
		}
	}
}

// forgetOnError makes the device forget its product on every error, including ctx cancellation.
func (d *VedirectDevice) forgetOnError(err *error) {
	if *err != nil {
		d.known = false
	}
}

// identify reads the device id (preceded by a ping if withPing) and checks it against the known product.
func (d *VedirectDevice) identify(ctx context.Context, withPing bool) (veproduct.Product, error) {
	if withPing {
		if err := d.vd.Ping(ctx); err != nil {
			return 0, classifyIdentifyError(ctx, fmt.Errorf("ping failed: %w", err))
		}
	}

	deviceId, err := d.vd.GetDeviceId(ctx)
	if err != nil {
		return 0, classifyIdentifyError(ctx, fmt.Errorf("cannot get DeviceId: %w", err))
	}

	product := veproduct.Product(deviceId)
	if d.known {
		if product != d.product {
			return 0, fmt.Errorf("%w: 0x%X -> 0x%X", ErrProductChanged, uint16(d.product), deviceId)
		}
		return product, nil
	}

	if !product.Exists() {
		return 0, fmt.Errorf("unknown product id 0x%X", deviceId)
	}
	rl, err := veregister.GetRegisterListByProduct(product)
	if err != nil {
		return 0, fmt.Errorf("cannot get register list: %w", err)
	}

	d.known = true
	d.product = product
	d.registers = rl
	clear(d.broken)
	d.cfg.OnConnect(product)
	return product, nil
}

// classifyIdentifyError turns errors of a silent device into ErrDeviceLost and ctx cancellation into its cause.
func classifyIdentifyError(ctx context.Context, err error) error {
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	if isDeviceLost(err) {
		return fmt.Errorf("%w: %w", ErrDeviceLost, err)
	}
	return err
}

func isDeviceLost(err error) bool {
	return errors.Is(err, vedirect.ErrCommandTimeout) ||
		errors.Is(err, vedirect.ErrProtocol) ||
		errors.Is(err, io.EOF)
}

// isRecoverable reports whether err only concerns a single register.
func isRecoverable(err error) bool {
	// ErrInvalidRegisterData wraps ErrProtocol, so it must be checked before isDeviceLost is considered.
	return errors.Is(err, vedirect.ErrInvalidRegisterData) ||
		errors.Is(err, vedirect.ErrUnknownId) ||
		errors.Is(err, vedirect.ErrorNotSupported) ||
		errors.Is(err, vedirect.ErrorParameterError) ||
		errors.Is(err, vedirect.ErrUnknownFlag) ||
		errors.Is(err, ErrInvalidValue)
}

// poll reads all registers passing the filter and delivers them to h. Static registers are only read if static is set.
func (d *VedirectDevice) poll(ctx context.Context, h ValueHandler, static bool) error {
	rl := d.registers
	if err := pollList(ctx, d, rl.NumberRegisters, static, d.readNumber,
		func(r veregister.NumberRegisterStruct, v float64) {
			h.Number(NumberRegisterValue{NumberRegisterStruct: r, value: v})
		}); err != nil {
		return err
	}
	if err := pollList(ctx, d, rl.TextRegisters, static, d.readText,
		func(r veregister.TextRegisterStruct, v string) {
			h.Text(TextRegisterValue{TextRegisterStruct: r, value: v})
		}); err != nil {
		return err
	}
	if err := pollList(ctx, d, rl.EnumRegisters, static, d.readEnum,
		func(r veregister.EnumRegisterStruct, v veconst.Enum) {
			h.Enum(EnumRegisterValue{EnumRegisterStruct: r, value: v})
		}); err != nil {
		return err
	}
	if err := pollList(ctx, d, rl.FieldListRegisters, static, d.readFieldList,
		func(r veregister.FieldListRegisterStruct, v veconst.EnumSet) {
			h.FieldList(FieldListValue{FieldListRegisterStruct: r, value: v})
		}); err != nil {
		return err
	}
	return context.Cause(ctx)
}

func pollList[R veregister.Register, V any](
	ctx context.Context,
	d *VedirectDevice,
	registers []R,
	static bool,
	read func(context.Context, R) (V, error),
	deliver func(R, V),
) error {
	for _, r := range registers {
		if err := context.Cause(ctx); err != nil {
			return err
		}
		if (!static && r.Static()) || !d.cfg.RegisterFilter(r) {
			continue
		}

		v, err := read(ctx, r)
		if err != nil {
			if cause := context.Cause(ctx); cause != nil {
				return cause
			}
			if !isRecoverable(err) {
				if isDeviceLost(err) {
					return fmt.Errorf("%w: %w", ErrDeviceLost, err)
				}
				return err
			}
			if _, isBroken := d.broken[r.Address()]; !isBroken {
				d.broken[r.Address()] = struct{}{}
				d.cfg.OnRecoverableError(err)
			}
			continue
		}

		delete(d.broken, r.Address())
		deliver(r, v)
	}
	return nil
}

// readNumber returns NaN if the device reports the register as not available.
func (d *VedirectDevice) readNumber(ctx context.Context, r veregister.NumberRegisterStruct) (float64, error) {
	if r.Factor() == 0 {
		return 0, fmt.Errorf("number register '%s' (0x%04X): %w: factor is zero", r.Name(), r.Address(), ErrInvalidRegister)
	}

	var value float64
	var na bool
	var err error
	if r.Signed() {
		var v int64
		v, na, err = d.vd.GetIntNA(ctx, r.Address())
		value = float64(v)
	} else {
		var v uint64
		v, na, err = d.vd.GetUintNA(ctx, r.Address())
		value = float64(v)
	}
	if err != nil {
		return 0, fmt.Errorf("fetching number register '%s' failed: %w", r.Name(), err)
	}
	if na {
		return math.NaN(), nil
	}
	return value/float64(r.Factor()) + r.Offset(), nil
}

func (d *VedirectDevice) readText(ctx context.Context, r veregister.TextRegisterStruct) (string, error) {
	value, err := d.vd.GetString(ctx, r.Address())
	if err != nil {
		return "", fmt.Errorf("fetching text register '%s' failed: %w", r.Name(), err)
	}
	return strings.TrimSpace(value), nil // various devices have trailing spaces in their text registers
}

func (d *VedirectDevice) readEnum(ctx context.Context, r veregister.EnumRegisterStruct) (veconst.Enum, error) {
	raw, err := d.vd.GetUint(ctx, r.Address())
	if err != nil {
		return nil, fmt.Errorf("fetching enum register '%s' failed: %w", r.Name(), err)
	}
	e := r.Factory().NewEnum(int(raw))
	if !e.Valid() {
		return nil, fmt.Errorf("decoding enum register '%s' (0x%04X) failed: %w: raw value 0x%X", r.Name(), r.Address(), ErrInvalidValue, raw)
	}
	return e, nil
}

func (d *VedirectDevice) readFieldList(ctx context.Context, r veregister.FieldListRegisterStruct) (veconst.EnumSet, error) {
	raw, err := d.vd.GetUint(ctx, r.Address())
	if err != nil {
		return nil, fmt.Errorf("fetching field list register '%s' failed: %w", r.Name(), err)
	}
	fl := r.Factory().NewFieldList(uint(raw))
	if !fl.Valid() {
		return nil, fmt.Errorf("decoding field list register '%s' (0x%04X) failed: %w: raw value 0x%X", r.Name(), r.Address(), ErrInvalidValue, raw)
	}
	return fl, nil
}
