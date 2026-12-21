package registerapi

import (
	"context"
	"errors"
	"fmt"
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

	err = d.receive(ctx, func(adv veble.DedupAdvertisement) (progress, done bool, err error) {
		ef, ok := d.decodeHeader(adv.Advertisement)
		if !ok {
			return false, false, nil
		}
		if err = d.identify(ef); err != nil {
			return false, false, err
		}
		p = ef.Product
		return true, true, nil
	})
	return
}

// FetchAll waits for the next advertisement that decodes successfully and returns its values.
func (d *BleDevice) FetchAll(ctx context.Context) (rv RegisterValues, err error) {
	defer d.forgetOnError(&err)

	err = d.receive(ctx, func(adv veble.DedupAdvertisement) (progress, done bool, err error) {
		rec, ef, ok := d.decodeRecord(adv.Advertisement)
		if !ok {
			return false, false, nil
		}
		if err = d.identify(ef); err != nil {
			return false, false, err
		}

		var h ValueHandler
		rv, h = newRegisterValues(d.registers)
		return true, true, d.deliver(adv, rec, h)
	})
	return
}

func (d *BleDevice) Stream(ctx context.Context, h ValueHandler) (err error) {
	if err = h.validate(); err != nil {
		return
	}
	defer d.forgetOnError(&err)

	return d.receive(ctx, func(adv veble.DedupAdvertisement) (progress, done bool, err error) {
		rec, ef, ok := d.decodeRecord(adv.Advertisement)
		if !ok {
			return false, false, nil
		}
		if err = d.identify(ef); err != nil {
			return false, false, err
		}
		return true, false, d.deliver(adv, rec, h)
	})
}

// forgetOnError makes the device forget its product on every error, including ctx cancellation.
func (d *BleDevice) forgetOnError(err *error) {
	if *err != nil {
		d.known = false
	}
}

// receive subscribes and passes every advertisement to handle until it reports done or returns an error.
// The timeout restarts whenever handle reports progress, i.e. it only measures the time without a usable advertisement.
func (d *BleDevice) receive(
	ctx context.Context,
	handle func(adv veble.DedupAdvertisement) (progress, done bool, err error),
) error {
	ch, unsubscribe := d.mux.Subscribe(d.cfg.Address)
	defer unsubscribe()

	timer := time.NewTimer(d.cfg.AdvertisementTimeout)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-timer.C:
			return fmt.Errorf("%w: %w", ErrDeviceLost, ErrAdvertisementTimeout)
		case adv, ok := <-ch:
			if !ok {
				return ErrSourceClosed
			}
			progress, done, err := handle(adv)
			if err != nil {
				return err
			}
			if done {
				return nil
			}
			if progress {
				timer.Reset(d.cfg.AdvertisementTimeout)
			}
		}
	}
}

// decodeHeader decodes the unencrypted part of the advertisement. It returns false if the advertisement is to be skipped.
func (d *BleDevice) decodeHeader(adv veble.Advertisement) (ef veble.EncryptedFrame, ok bool) {
	ef, err := adv.Decode(d.log)
	switch {
	case err == nil:
		return ef, true
	case errors.Is(err, veble.ErrNotVictron), errors.Is(err, veble.ErrInvalidPrefix):
		d.log.Printf("ignoring advertisement: %v", err)
	default:
		d.cfg.OnRecoverableError(fmt.Errorf("decoding frame failed: %w", err))
	}
	return ef, false
}

// decodeRecord decrypts and decodes the advertisement. It returns false if the advertisement is to be skipped.
func (d *BleDevice) decodeRecord(adv veble.Advertisement) (rec any, ef veble.EncryptedFrame, ok bool) {
	ef, ok = d.decodeHeader(adv)
	if !ok {
		return
	}

	df, err := veble.DecryptFrame(ef, d.cfg.EncryptionKey, d.log)
	if err != nil {
		d.cfg.OnRecoverableError(fmt.Errorf("decrypting frame failed: %w", err))
		return nil, ef, false
	}

	rec, err = veblerecord.Decode(df.RecordType, df.DecryptedBytes)
	if err != nil {
		d.cfg.OnRecoverableError(fmt.Errorf("decoding record failed: %w", err))
		return nil, ef, false
	}
	return rec, ef, true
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
func (d *BleDevice) deliver(adv veble.DedupAdvertisement, rec any, h ValueHandler) error {
	f, err := mapBleRecord(rec)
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
