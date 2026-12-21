package registerapi

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"math"
	"time"

	"github.com/koestler/go-victron/veble"
	"github.com/koestler/go-victron/veblerecord"
	"github.com/koestler/go-victron/veconst"
	"github.com/koestler/go-victron/velog"
	"github.com/koestler/go-victron/veproduct"
	"github.com/koestler/go-victron/veregister"
)

var _ Device = (*BleDevice)(nil)

// BleDevice delivers the registers of a Victron device from its Instant Readout advertisements.
// See Device for the shared semantics.
//
// Subscriptions are short-lived (one per call), so no advertisement is buffered between calls.
type BleDevice struct {
	cfg BleConfig
	mux BleMux
	log velog.Logger

	known      bool // a product was identified and no error was returned since
	product    veproduct.Product
	recordType veconst.BleRecordType
	registers  veregister.RegisterList
}

// NewBle validates the config and stores the mux. It performs no I/O and never closes the mux.
func NewBle(cfg BleConfig, mux BleMux) (*BleDevice, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	var l velog.Logger = velog.NoOpLogger{}
	if cfg.DebugLogger != nil {
		l = cfg.DebugLogger
	}
	return &BleDevice{cfg: cfg, mux: mux, log: l}, nil
}

// Ping waits for an advertisement and returns the product of its unencrypted header.
func (d *BleDevice) Ping(ctx context.Context) (p veproduct.Product, err error) {
	defer d.forgetOnError(&err)

	for f, err := range d.frames(ctx, false) {
		if err != nil {
			return 0, err
		}
		if err := d.identify(f.ef); err != nil {
			return 0, err
		}
		return f.ef.Product, nil
	}
	return 0, ErrSourceClosed // not reached: frames always ends with an error
}

// FetchAll waits for the next advertisement that decodes successfully and returns its values.
func (d *BleDevice) FetchAll(ctx context.Context) (rv RegisterValues, err error) {
	defer d.forgetOnError(&err)

	for f, err := range d.frames(ctx, true) {
		if err != nil {
			return rv, err
		}
		if err := d.identify(f.ef); err != nil {
			return rv, err
		}
		rv, h := newRegisterValues(d.registers)
		return rv, d.deliver(f, h)
	}
	return rv, ErrSourceClosed // not reached: frames always ends with an error
}

func (d *BleDevice) Stream(ctx context.Context, h ValueHandler) (err error) {
	if err = h.validate(); err != nil {
		return
	}
	defer d.forgetOnError(&err)

	for f, err := range d.frames(ctx, true) {
		if err != nil {
			return err
		}
		if err := d.identify(f.ef); err != nil {
			return err
		}
		if err := d.deliver(f, h); err != nil {
			return err
		}
	}
	return ErrSourceClosed // not reached: frames always ends with an error
}

// forgetOnError makes the device forget its product on every error, including ctx cancellation.
func (d *BleDevice) forgetOnError(err *error) {
	if *err != nil {
		d.known = false
	}
}

// bleFrame is a usable advertisement: its header decoded and, unless only the header was requested, its record.
type bleFrame struct {
	adv veble.DedupAdvertisement
	ef  veble.EncryptedFrame
	rec any // nil if only the header was decoded
}

// frames subscribes and yields the usable advertisements until the consumer stops or an error ends the sequence.
// Every sequence ends with an error: ctx done, ErrDeviceLost or ErrSourceClosed.
// The timeout restarts after each yielded frame, so it only measures the time without a usable advertisement;
// ignored and failed advertisements do not restart it.
// The subscription lives exactly as long as the iteration.
func (d *BleDevice) frames(ctx context.Context, decodeRecord bool) iter.Seq2[bleFrame, error] {
	return func(yield func(bleFrame, error) bool) {
		ch, unsubscribe := d.mux.Subscribe(d.cfg.Address)
		defer unsubscribe()

		timer := time.NewTimer(d.cfg.AdvertisementTimeout)
		defer timer.Stop()

		for {
			select {
			case <-ctx.Done():
				yield(bleFrame{}, context.Cause(ctx))
				return
			case <-timer.C:
				yield(bleFrame{}, fmt.Errorf("%w: %w", ErrDeviceLost, ErrAdvertisementTimeout))
				return
			case adv, ok := <-ch:
				if !ok {
					yield(bleFrame{}, ErrSourceClosed)
					return
				}
				f, ok := d.decode(adv, decodeRecord)
				if !ok {
					continue
				}
				if !yield(f, nil) {
					return
				}
				timer.Reset(d.cfg.AdvertisementTimeout)
			}
		}
	}
}

// decode returns false if the advertisement is to be skipped. Problems are reported via OnRecoverableError,
// except advertisements that are not Instant Readout frames, which are ignored silently.
func (d *BleDevice) decode(adv veble.DedupAdvertisement, decodeRecord bool) (bleFrame, bool) {
	f := bleFrame{adv: adv}

	ef, err := adv.Decode(d.log)
	switch {
	case err == nil:
		f.ef = ef
	case errors.Is(err, veble.ErrNotVictron), errors.Is(err, veble.ErrInvalidPrefix):
		d.log.Printf("ignoring advertisement: %v", err)
		return f, false
	default:
		d.cfg.OnRecoverableError(fmt.Errorf("decoding frame failed: %w", err))
		return f, false
	}
	if !decodeRecord {
		return f, true
	}

	df, err := veble.DecryptFrame(ef, d.cfg.EncryptionKey, d.log)
	if err != nil {
		d.cfg.OnRecoverableError(fmt.Errorf("decrypting frame failed: %w", err))
		return f, false
	}
	if f.rec, err = veblerecord.Decode(df.RecordType, df.DecryptedBytes); err != nil {
		d.cfg.OnRecoverableError(fmt.Errorf("decoding record failed: %w", err))
		return f, false
	}
	return f, true
}

// identify compares the product and record type of the frame with the known ones. The first frame selects the register list.
func (d *BleDevice) identify(ef veble.EncryptedFrame) error {
	if d.known {
		if ef.Product != d.product || ef.RecordType != d.recordType {
			return fmt.Errorf("%w: product 0x%X, record type 0x%02x -> product 0x%X, record type 0x%02x",
				ErrProductChanged, uint16(d.product), uint8(d.recordType), uint16(ef.Product), uint8(ef.RecordType))
		}
		return nil
	}

	rl, err := veregister.GetBleRegisterListByRecordType(ef.RecordType)
	if err != nil {
		return fmt.Errorf("cannot get register list: %w", err)
	}

	d.known = true
	d.product = ef.Product
	d.recordType = ef.RecordType
	d.registers = rl
	d.cfg.OnConnect(ef.Product)
	return nil
}

// deliver maps the record and the reception data to register values and passes those passing the filter to h.
func (d *BleDevice) deliver(frame bleFrame, h ValueHandler) error {
	adv := frame.adv
	f, err := mapBleRecord(frame.rec)
	if err != nil {
		return err
	}
	f.numbers["Rssi"] = float64(adv.RSSI)
	f.numbers["ReceivedCount"] = float64(adv.PrevReceivedCount)
	texts := map[string]string{"Address": adv.Address, "Name": adv.Name}

	for _, r := range d.registers.NumberRegisters {
		if !d.cfg.RegisterFilter(r) {
			continue
		}
		// Fields which are not part of a packet (e.g. the aux input of a battery monitor) are not available.
		v, ok := f.numbers[r.Name()]
		if !ok {
			v = math.NaN()
		}
		h.Number(NumberRegisterValue{NumberRegisterStruct: r, value: v/float64(r.Factor()) + r.Offset()})
	}
	for _, r := range d.registers.TextRegisters {
		if v, ok := texts[r.Name()]; ok && d.cfg.RegisterFilter(r) {
			h.Text(TextRegisterValue{TextRegisterStruct: r, value: v})
		}
	}
	for _, r := range d.registers.EnumRegisters {
		if v, ok := f.enums[r.Name()]; ok && d.cfg.RegisterFilter(r) {
			h.Enum(EnumRegisterValue{EnumRegisterStruct: r, value: v})
		}
	}
	for _, r := range d.registers.FieldListRegisters {
		if v, ok := f.fieldLists[r.Name()]; ok && d.cfg.RegisterFilter(r) {
			h.FieldList(FieldListValue{FieldListRegisterStruct: r, value: v})
		}
	}
	return nil
}
