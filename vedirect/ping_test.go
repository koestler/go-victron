package vedirect_test

import (
	"testing"

	"github.com/koestler/go-victron/vedirect"
)

func TestPingResponse(t *testing.T) {
	t.Run("docs example: application 1.16", func(t *testing.T) {
		p := vedirect.PingResponse(0x4116)
		if got, expect := p.Type(), vedirect.FirmwareApplication; got != expect {
			t.Errorf("Type: expected %v but got %v", expect, got)
		}
		if got, expect := p.Major(), uint8(1); got != expect {
			t.Errorf("Major: expected %d but got %d", expect, got)
		}
		if got, expect := p.Minor(), uint8(0x16); got != expect {
			t.Errorf("Minor: expected 0x%x but got 0x%x", expect, got)
		}
		if got := p.ReleaseCandidate(); got != 0 {
			t.Errorf("ReleaseCandidate: expected 0 but got %q", got)
		}
		if got, expect := p.Version(), "1.16"; got != expect {
			t.Errorf("Version: expected %q but got %q", expect, got)
		}
		if got, expect := p.String(), "application 1.16"; got != expect {
			t.Errorf("String: expected %q but got %q", expect, got)
		}
	})

	t.Run("release candidate D of 1.01", func(t *testing.T) {
		p := vedirect.PingResponse(0xD101)
		if got, expect := p.Type(), vedirect.FirmwareReleaseCandidate; got != expect {
			t.Errorf("Type: expected %v but got %v", expect, got)
		}
		if got, expect := p.Major(), uint8(1); got != expect {
			t.Errorf("Major: expected %d but got %d", expect, got)
		}
		if got, expect := p.Minor(), uint8(0x01); got != expect {
			t.Errorf("Minor: expected 0x%x but got 0x%x", expect, got)
		}
		if got, expect := p.ReleaseCandidate(), 'D'; got != expect {
			t.Errorf("ReleaseCandidate: expected %q but got %q", expect, got)
		}
		if got, expect := p.Version(), "D1.01"; got != expect {
			t.Errorf("Version: expected %q but got %q", expect, got)
		}
		if got, expect := p.String(), "release candidate D1.01"; got != expect {
			t.Errorf("String: expected %q but got %q", expect, got)
		}
	})
}
