package veconst

import (
	"encoding/json/v2"
	"testing"
)

func TestEnumSetMarshalJSON(t *testing.T) {
	b, err := json.Marshal(InverterOffReasons(1<<4 | 1<<0))
	if err != nil {
		t.Fatal(err)
	}
	const want = `["No input power","Internal reason (see alarm reason)"]`
	if string(b) != want {
		t.Errorf("got %s, want %s", b, want)
	}
	b, _ = json.Marshal(InverterOffReasons(0))
	if string(b) != `[]` {
		t.Errorf("got %s, want []", b)
	}
}
