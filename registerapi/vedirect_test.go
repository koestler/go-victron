package registerapi

import (
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"

	"github.com/koestler/go-victron/internal/vetest"
	"github.com/koestler/go-victron/vedirect"
	"github.com/koestler/go-victron/veproduct"
	"github.com/koestler/go-victron/veregister"
)

const (
	solarProduct   = veproduct.Product(0xA056)
	addrGroupId    = 0x0104 // static
	addrInternalT  = 0xEDDB // not static
	otherProductId = ":157A05D\n"
)

func solarIoMap() map[string]string {
	return map[string]string{
		":154\n": "\x00\r\nSER#\tHQ19499RHC5\r\nV\t11880\r\nI\t0\r\nVPV\t10\r\nPPV\t0\r\nCS\t0\r\n" +
			"MPPT\t0\r\nOR\t0x00000001\r\nERR\t0\r\nLOAD\tON\r\nH19\t4803\r\nH20\t0\r\nH21\t0\r\nH22\t" +
			"0\r\nH23\t0\r\nHSDS\t298\r\nChecksum\t :56141AE\n", // Ping
		":451\n":       ":156A05E\n",       // GetDeviceId() = 0xA056
		":704010049\n": ":70401000A3F\n",   // GetUint(0x104) = 10
		":7DBED0086\n": ":7DBED00680B13\n", // GetInt(0xEDDB) = 2920
	}
}

func newTestVedirect(t *testing.T, ioMap map[string]string, opts ...func(*VedirectConfig)) (*VedirectDevice, *int) {
	t.Helper()
	cfg := DefaultVedirectConfig()
	cfg.PollInterval = time.Millisecond
	cfg.RegisterFilter = func(r veregister.Register) bool {
		return r.Address() == addrGroupId || r.Address() == addrInternalT
	}
	connects := new(int)
	cfg.OnConnect = func(p veproduct.Product) {
		if p != solarProduct {
			t.Errorf("OnConnect: unexpected product %v", p)
		}
		*connects++
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	d, err := NewVedirect(cfg, vetest.NewLookupIOPort(t, ioMap))
	if err != nil {
		t.Fatal(err)
	}
	return d, connects
}

func TestVedirectDevice(t *testing.T) {
	t.Run("FetchAll", func(t *testing.T) {
		d, connects := newTestVedirect(t, solarIoMap())

		rv, err := d.FetchAll(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := rv.NumberValues["GroupId"].Value(); got != 10 {
			t.Errorf("GroupId: got %v", got)
		}
		if got := rv.NumberValues["ChargerInternalTemperature"].Value(); got != 29.2 {
			t.Errorf("ChargerInternalTemperature: got %v", got)
		}
		if len(rv.GetList()) != 2 {
			t.Errorf("expected the filter to leave 2 values, got %d", len(rv.GetList()))
		}
		if *connects != 1 {
			t.Errorf("expected OnConnect once, got %d", *connects)
		}
	})

	t.Run("Ping, FetchAll and Stream fire OnConnect once", func(t *testing.T) {
		d, connects := newTestVedirect(t, solarIoMap())
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		if p, err := d.Ping(ctx); err != nil || p != solarProduct {
			t.Fatalf("Ping: %v, %v", p, err)
		}
		if _, err := d.FetchAll(ctx); err != nil {
			t.Fatal(err)
		}

		var groupIds, temperatures int
		h := DefaultValueHandler()
		h.Number = func(v NumberRegisterValue) {
			switch v.Address() {
			case addrGroupId:
				groupIds++
			case addrInternalT:
				if temperatures++; temperatures == 3 {
					cancel()
				}
			}
		}
		if err := d.Stream(ctx, h); !errors.Is(err, context.Canceled) {
			t.Errorf("expected context.Canceled, got %v", err)
		}
		if groupIds != 1 {
			t.Errorf("static register must only be polled in the first cycle, got %d", groupIds)
		}
		if *connects != 1 {
			t.Errorf("expected OnConnect once, got %d", *connects)
		}
	})

	t.Run("product change", func(t *testing.T) {
		ioMap := solarIoMap()
		d, connects := newTestVedirect(t, ioMap)

		if _, err := d.Ping(t.Context()); err != nil {
			t.Fatal(err)
		}
		ioMap[":451\n"] = otherProductId
		if _, err := d.FetchAll(t.Context()); !errors.Is(err, ErrProductChanged) {
			t.Errorf("expected ErrProductChanged, got %v", err)
		}

		// the error cleared the product, so the next identification connects again
		ioMap[":451\n"] = ":156A05E\n"
		if _, err := d.Ping(t.Context()); err != nil {
			t.Fatal(err)
		}
		if *connects != 2 {
			t.Errorf("expected OnConnect twice, got %d", *connects)
		}
	})

	t.Run("silent device", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			d, err := NewVedirect(DefaultVedirectConfig(), silentPort{})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := d.Ping(t.Context()); !errors.Is(err, ErrDeviceLost) || !errors.Is(err, io.EOF) {
				t.Errorf("expected ErrDeviceLost wrapping io.EOF, got %v", err)
			}
		})
	})

	t.Run("broken register is reported once", func(t *testing.T) {
		const (
			groupIdOk      = ":70401000A3F\n"
			groupIdUnknown = ":704010148\n" // flag UnknownId
		)
		ioMap := solarIoMap()
		var reported []error
		d, _ := newTestVedirect(t, ioMap, func(cfg *VedirectConfig) {
			cfg.OnRecoverableError = func(err error) { reported = append(reported, err) }
		})
		fetch := func(response string, expectedGroupId bool) {
			t.Helper()
			ioMap[":704010049\n"] = response
			rv, err := d.FetchAll(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := rv.NumberValues["GroupId"]; ok != expectedGroupId {
				t.Errorf("GroupId delivered: %v, expected %v", ok, expectedGroupId)
			}
		}

		fetch(groupIdUnknown, false)
		fetch(groupIdUnknown, false)
		if len(reported) != 1 || !errors.Is(reported[0], vedirect.ErrUnknownId) {
			t.Fatalf("expected one ErrUnknownId report, got %v", reported)
		}

		fetch(groupIdOk, true)
		fetch(groupIdUnknown, false)
		if len(reported) != 2 {
			t.Errorf("expected a failure after a successful read to be reported again, got %v", reported)
		}
	})

	t.Run("invalid handler", func(t *testing.T) {
		d, _ := newTestVedirect(t, nil)
		if err := d.Stream(t.Context(), ValueHandler{}); !errors.Is(err, ErrInvalidHandler) {
			t.Errorf("expected ErrInvalidHandler, got %v", err)
		}
	})

	t.Run("invalid config", func(t *testing.T) {
		c := DefaultVedirectConfig()
		c.PollInterval = 0
		if _, err := NewVedirect(c, nil); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("expected ErrInvalidConfig, got %v", err)
		}
	})
}

// silentPort accepts writes but never returns data.
type silentPort struct{}

func (silentPort) Read([]byte) (int, error)    { return 0, io.EOF }
func (silentPort) Write(b []byte) (int, error) { return len(b), nil }
func (silentPort) Close() error                { return nil }
func (silentPort) Flush() error                { return nil }
