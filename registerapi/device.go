package registerapi

import (
	"context"

	"github.com/koestler/go-victron/veble"
	"github.com/koestler/go-victron/veproduct"
)

// Device is implemented by *VedirectDevice and *BleDevice.
// A Device is NOT safe for concurrent use: Ping, FetchAll and Stream must not run in parallel.
// All handlers and callbacks run synchronously in the caller's goroutine, so a slow handler delays polling.
//
// Every error returned by a method (including ctx cancellation) makes the device forget its product, so the next
// successful identification fires OnConnect again.
type Device interface {
	// Ping identifies the device and returns its product. It never retries and fetches no registers.
	// If the product differs from an earlier identification, ErrProductChanged is returned.
	Ping(ctx context.Context) (veproduct.Product, error)

	// FetchAll fetches all registers passing Config.RegisterFilter once. It never retries.
	FetchAll(ctx context.Context) (RegisterValues, error)

	// Stream delivers register values until ctx is done or an error occurs. It returns context.Cause(ctx)
	// when ctx is done. Recoverable errors go to Config.OnRecoverableError; there is no reconnect.
	Stream(ctx context.Context, h ValueHandler) error
}

// BleMux is the source of advertisements; veblemux.Mux implements it.
type BleMux interface {
	// Subscribe returns a channel receiving the advertisements of the device with the given address.
	// unsubscribe removes the subscription and closes the channel; it must be idempotent.
	// The channel is also closed when the mux is closed.
	Subscribe(address string) (ch <-chan veble.DedupAdvertisement, unsubscribe func())
}

// ValueHandler has one func per register type. All funcs are mandatory (non-nil);
// start from DefaultValueHandler() so that new register types do not break callers.
type ValueHandler struct {
	Number    func(v NumberRegisterValue)
	Text      func(v TextRegisterValue)
	Enum      func(v EnumRegisterValue)
	FieldList func(v FieldListValue)
}

// DefaultValueHandler returns a ValueHandler with a no-op func for every register type.
func DefaultValueHandler() ValueHandler {
	return ValueHandler{
		Number:    func(NumberRegisterValue) {},
		Text:      func(TextRegisterValue) {},
		Enum:      func(EnumRegisterValue) {},
		FieldList: func(FieldListValue) {},
	}
}

func (h ValueHandler) validate() error {
	if h.Number == nil || h.Text == nil || h.Enum == nil || h.FieldList == nil {
		return ErrInvalidHandler
	}
	return nil
}
