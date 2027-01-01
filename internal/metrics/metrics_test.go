package metrics

import (
	"strings"
	"testing"
)

func TestEmergencyMetrics(t *testing.T) {
	SetEmergencyMode(true)
	SetSkipped("disk", true)

	out, err := dumpMetrics()
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"occult_emergency_mode_bool 1\n",
		`occult_skipped_bool{profile="disk"} 1` + "\n",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %q in output:\n%s", want, out)
		}
	}
}
