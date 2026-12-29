package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fakeTypes = `package unifi

type FirewallPolicy struct {
	// Only on UniFi Network 11.1.61 and later.
	Protocol *string 'json:"protocol,omitempty"' // all|ax.25|tcp
	Kept     *string 'json:"kept,omitempty"'     // same
	Dropped  *string 'json:"dropped,omitempty"'  // gone-next
	Free     *string 'json:"free,omitempty"'
}

type FirewallPolicyPatch struct {
	Protocol Opt[string] 'json:"protocol,omitzero"' // all|ax.25|tcp
}
`

func writeTypes(t *testing.T, root, rel, src string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(src, "'", "`")), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestValidatorPatternsReadsTheRealTypes is the positive control. Every other
// test here builds its own fixture, so a reader that silently returned nothing
// against the real generated files would still pass them -- and apidiff would
// report "no validator changes" forever, which is indistinguishable from a
// clean release.
func TestValidatorPatternsReadsTheRealTypes(t *testing.T) {
	patterns, found, err := validatorPatterns("../..")
	if err != nil {
		t.Fatalf("validatorPatterns: %v", err)
	}
	if !found {
		t.Fatal("no generated types found in the repository")
	}
	if len(patterns) < 100 {
		t.Fatalf("read %d patterns from the real types; the reader is not working", len(patterns))
	}
	if _, ok := patterns["FirewallRule.protocol"]; !ok {
		t.Error("FirewallRule.protocol missing; keys are not Type.wire_name")
	}
	if _, ok := patterns["settings.GuestAccess.expire"]; !ok {
		t.Error("settings.GuestAccess.expire missing; the settings package is not being read")
	}
}

// A patch repeats its type's patterns, so reading both would report one edit
// twice.
func TestValidatorPatternsSkipsPatches(t *testing.T) {
	base := t.TempDir()
	writeTypes(t, base, "unifi/firewall_policy.generated.go", fakeTypes)
	patterns, _, err := validatorPatterns(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(patterns) != 3 {
		t.Fatalf("got %d patterns, want 3: %v", len(patterns), patterns)
	}
}

func TestValidatorSurfaceDeltaReportsEachDirection(t *testing.T) {
	base := t.TempDir()
	writeTypes(t, base, "unifi/firewall_policy.generated.go", fakeTypes)

	current := t.TempDir()
	writeTypes(t, current, "unifi/firewall_policy.generated.go", strings.NewReplacer(
		`// all|ax.25|tcp`, `// all|ax\.25|tcp`,
		`Dropped  *string 'json:"dropped,omitempty"'  // gone-next`, `Appeared *string 'json:"appeared,omitempty"' // brand-new`,
	).Replace(fakeTypes))

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(current); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	changed, added, removed, err := validatorSurfaceDelta(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 1 || !strings.Contains(changed[0], "FirewallPolicy.protocol") {
		t.Errorf("changed = %v, want the protocol pattern", changed)
	}
	if len(changed) == 1 {
		if !strings.Contains(changed[0], `was all|ax.25|tcp`) || !strings.Contains(changed[0], `now all|ax\.25|tcp`) {
			t.Errorf("changed entry does not show both sides:\n%s", changed[0])
		}
	}
	if len(added) != 1 || added[0] != "FirewallPolicy.appeared" {
		t.Errorf("added = %v, want FirewallPolicy.appeared", added)
	}
	if len(removed) != 1 || removed[0] != "FirewallPolicy.dropped" {
		t.Errorf("removed = %v, want FirewallPolicy.dropped", removed)
	}
}

// TestValidatorPatternsReportsAMissingTree pins the flag validatorSurfaceDelta
// reads to tell "the baseline has no generated types" from "nothing
// changed".
//
// This used to assert the outcome instead, by calling validatorSurfaceDelta
// with an empty baseline and expecting no report. That test could not fail:
// validatorSurfaceDelta reads the current types from ".", which is cmd/apidiff
// when the test runs, and there are none there either -- so both sides
// were empty and the early return it meant to cover made no difference.
// Deleting that return outright left the package green. The flag is the part
// that can actually be tested from here.
func TestValidatorPatternsReportsAMissingTree(t *testing.T) {
	if _, found, err := validatorPatterns(t.TempDir()); err != nil || found {
		t.Errorf("validatorPatterns(empty tree) found = %v, err = %v; want false, nil", found, err)
	}
}

func TestValidatorSectionRendering(t *testing.T) {
	clean := validatorSection("v1.110.0", nil, nil, nil)
	if !strings.Contains(clean, "No validator changes") {
		t.Errorf("clean section = %q", clean)
	}
	section := validatorSection("v1.110.0", []string{"A.b\n    was x\n    now y"}, nil, nil)
	for _, want := range []string{"Validator surface", "A.b", "refuse a value it used to accept"} {
		if !strings.Contains(section, want) {
			t.Errorf("section missing %q in:\n%s", want, section)
		}
	}
}
