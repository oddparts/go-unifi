package fields

import (
	"os"
	"path/filepath"
	"testing"
)

func TestModuleRootFromPassesOverNestedModules(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "cmd", "fields")
	for _, dir := range []string{nested, filepath.Join(root, "schemas")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, mod := range []string{filepath.Join(root, "go.mod"), filepath.Join(root, "cmd", "go.mod")} {
		if err := os.WriteFile(mod, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := ModuleRootFrom(nested); got != root {
		t.Errorf("ModuleRootFrom(%s) = %q, want %q", nested, got, root)
	}
}
