package registerapi

import (
	"errors"
	"testing"
)

func TestValidate(t *testing.T) {
	validBle := func() BleConfig {
		c := DefaultBleConfig()
		c.Address = "e6:75:a3:1e:a8:72"
		c.EncryptionKey = make([]byte, 16)
		return c
	}

	t.Run("valid", func(t *testing.T) {
		if err := DefaultVedirectConfig().validate(); err != nil {
			t.Errorf("vedirect: %v", err)
		}
		if err := validBle().validate(); err != nil {
			t.Errorf("ble: %v", err)
		}
		if err := DefaultValueHandler().validate(); err != nil {
			t.Errorf("handler: %v", err)
		}
	})

	invalid := map[string]func() error{
		"nil filter":        func() error { c := DefaultVedirectConfig(); c.RegisterFilter = nil; return c.validate() },
		"nil on connect":    func() error { c := DefaultVedirectConfig(); c.OnConnect = nil; return c.validate() },
		"nil on error":      func() error { c := DefaultVedirectConfig(); c.OnRecoverableError = nil; return c.validate() },
		"poll interval":     func() error { c := DefaultVedirectConfig(); c.PollInterval = 0; return c.validate() },
		"ble default":       func() error { return DefaultBleConfig().validate() },
		"ble empty address": func() error { c := validBle(); c.Address = ""; return c.validate() },
		"ble key length":    func() error { c := validBle(); c.EncryptionKey = make([]byte, 15); return c.validate() },
		"ble timeout":       func() error { c := validBle(); c.AdvertisementTimeout = 0; return c.validate() },
		"handler nil func":  func() error { h := DefaultValueHandler(); h.Enum = nil; return h.validate() },
	}
	for name, f := range invalid {
		t.Run(name, func(t *testing.T) {
			if err := f(); !errors.Is(err, ErrInvalidConfig) {
				t.Errorf("expected ErrInvalidConfig, got %v", err)
			}
		})
	}

	t.Run("handler error is ErrInvalidHandler", func(t *testing.T) {
		if err := (ValueHandler{}).validate(); !errors.Is(err, ErrInvalidHandler) {
			t.Errorf("expected ErrInvalidHandler, got %v", err)
		}
	})
}
