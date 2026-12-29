package main

import (
	"strings"
	"testing"

	"oddparts.dev/go-unifi/internal/behavior"
)

// TestReadOnlyFileJoinsTheReleases checks a field any one release reports
// read-only is dropped for all of them, listed once.
func TestReadOnlyFileJoinsTheReleases(t *testing.T) {
	src, err := generateReadOnlyFile([]releaseBehavior{
		{Release: "10.6.109", Measured: behavior.Artifact{Writes: map[string]behavior.WriteContract{
			"BGPConfig": {ReadOnly: []string{"last_error", "error"}},
			"Nat":       {},
		}}},
		{Release: "11.1.61", DeclaredReadOnly: map[string][]string{"BGPConfig": {"error", "state"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{
	"BGPConfig": {"error", "last_error", "state"},
}`; !strings.Contains(string(src), want) {
		t.Errorf("read-only file lacks %s:\n%s", want, src)
	}
}
