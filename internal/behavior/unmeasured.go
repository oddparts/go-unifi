package behavior

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// UnmeasuredPath lists the recording runs that a new capture still needs, one
// to a line. While it exists, Path may hold facts of the release before.
const UnmeasuredPath = "schemas/UNMEASURED"

// Unmeasured returns the recording runs still to be made, none without a file.
func Unmeasured(root string) ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(root, UnmeasuredPath))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return strings.FieldsFunc(string(raw), func(r rune) bool { return r == '\n' }), err
}

// WriteUnmeasured replaces the list; an empty one removes the file.
func WriteUnmeasured(root string, runs []string) error {
	path := filepath.Join(root, UnmeasuredPath)
	if len(runs) == 0 {
		if err := os.Remove(path); !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return os.WriteFile(path, []byte(strings.Join(runs, "\n")+"\n"), 0o644)
}
