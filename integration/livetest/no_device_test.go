package livetest

import "testing"

type fatalNote struct {
	testing.TB
	fatal bool
}

func (*fatalNote) Helper()                 {}
func (*fatalNote) Logf(string, ...any)     {}
func (n *fatalNote) Fatalf(string, ...any) { n.fatal = true }

func TestNoDeviceFailsOnlyWhereItShouldHaveBeenMeasured(t *testing.T) {
	for _, tc := range []struct {
		write, harness string
		fatal          bool
	}{
		{"1", "uos-seeded", true},
		{"1", "", true},
		{"1", "uos", false},
		{"", "uos-seeded", false},
	} {
		t.Setenv("BEHAVIOR_WRITE", tc.write)
		t.Setenv("UNIFI_TEST_HARNESS", tc.harness)
		note := &fatalNote{TB: t}
		NoDevice(note, "gateway")
		if note.fatal != tc.fatal {
			t.Errorf("write=%q harness=%q: fatal = %t", tc.write, tc.harness, note.fatal)
		}
	}
}
