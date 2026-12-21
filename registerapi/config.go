package registerapi

import (
	"fmt"
	"time"

	"github.com/koestler/go-victron/vedirect"
	"github.com/koestler/go-victron/velog"
	"github.com/koestler/go-victron/veproduct"
	"github.com/koestler/go-victron/veregister"
)

const (
	DefaultPollInterval         = 500 * time.Millisecond
	DefaultAdvertisementTimeout = 10 * time.Second

	bleEncryptionKeyLength = 16
)

// Config is shared by both transports. All fields are mandatory (non-nil) so that the library
// can call them without nil checks. Start from DefaultConfig() and override what you need.
type Config struct {
	// RegisterFilter returns true if a register shall be fetched / delivered. It is evaluated for every register
	// on every cycle, so it must be cheap. VE.Direct never polls a register that is filtered out.
	RegisterFilter func(r veregister.Register) bool

	OnConnect          func(p veproduct.Product) // the device was identified for the first time
	OnRecoverableError func(err error)           // a single register / frame failed; the operation continues
}

type VedirectConfig struct {
	Config
	Vedirect     vedirect.Config // named field: two embedded types named Config would clash
	PollInterval time.Duration   // must be > 0
}

type BleConfig struct {
	Config
	Address              string        // mandatory, non-empty: passed to BleMux.Subscribe
	EncryptionKey        []byte        // mandatory, 16 bytes
	AdvertisementTimeout time.Duration // must be > 0
	DebugLogger          velog.Logger  // optional: nil = no debug output
}

// DefaultConfig returns a Config that includes all registers and has no-op callbacks.
func DefaultConfig() Config {
	return Config{
		RegisterFilter:     func(veregister.Register) bool { return true },
		OnConnect:          func(veproduct.Product) {},
		OnRecoverableError: func(error) {},
	}
}

func DefaultVedirectConfig() VedirectConfig {
	return VedirectConfig{
		Config:       DefaultConfig(),
		Vedirect:     vedirect.DefaultConfig(),
		PollInterval: DefaultPollInterval,
	}
}

// DefaultBleConfig leaves Address and EncryptionKey unset; they have no sensible default.
func DefaultBleConfig() BleConfig {
	return BleConfig{
		Config:               DefaultConfig(),
		AdvertisementTimeout: DefaultAdvertisementTimeout,
	}
}

func (c Config) validate() error {
	if c.RegisterFilter == nil {
		return fmt.Errorf("%w: RegisterFilter is nil", ErrInvalidConfig)
	}
	if c.OnConnect == nil {
		return fmt.Errorf("%w: OnConnect is nil", ErrInvalidConfig)
	}
	if c.OnRecoverableError == nil {
		return fmt.Errorf("%w: OnRecoverableError is nil", ErrInvalidConfig)
	}
	return nil
}

func (c VedirectConfig) validate() error {
	if err := c.Config.validate(); err != nil {
		return err
	}
	if c.PollInterval <= 0 {
		return fmt.Errorf("%w: PollInterval must be > 0", ErrInvalidConfig)
	}
	return nil
}

func (c BleConfig) validate() error {
	if err := c.Config.validate(); err != nil {
		return err
	}
	if c.Address == "" {
		return fmt.Errorf("%w: Address is empty", ErrInvalidConfig)
	}
	if len(c.EncryptionKey) != bleEncryptionKeyLength {
		return fmt.Errorf("%w: EncryptionKey must be %d bytes", ErrInvalidConfig, bleEncryptionKeyLength)
	}
	if c.AdvertisementTimeout <= 0 {
		return fmt.Errorf("%w: AdvertisementTimeout must be > 0", ErrInvalidConfig)
	}
	return nil
}
