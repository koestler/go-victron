package veblerecord

import "testing"

func TestTestRecordString(t *testing.T) {
	r := TestRecord{
		Uptime:      1.5,
		Temperature: 2.5,
	}

	expected := `Uptime		= 1.5
Temperature	= 2.5
`

	if got := r.String(); got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
