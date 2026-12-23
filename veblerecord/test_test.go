package veblerecord

import "testing"

func TestTestString(t *testing.T) {
	r := Test{
		Uptime:      1.5,
		Temperature: 2.5,
	}

	expected := `
Uptime      = 2 s
Temperature = 2 °C
`

	if got := r.String(); "\n"+got != expected {
		t.Errorf("unexpected output, got:\n%s\nexpected:\n%s", got, expected)
	}
}
