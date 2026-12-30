package behavior

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// MeasuredPath names the captured artifact, by digest, Network build and UniFi
// OS revision, and lists the recording runs that finished on it. Until all have, Path may hold facts of the release
// before, or of a run that broke off.
const MeasuredPath = "schemas/MEASURED"

// RecordedMarker starts the line a probe logs, followed by its test's name,
// when it skips because what it recorded is that there is nothing to measure.
const RecordedMarker = "RECORDED: "

// RecordingRuns are the parts the capture workflow measures a release in.
var RecordingRuns = []string{
	RecordingRun("^TestIntegration[A-F]", "^TestIntegrationApplicability"),
	RecordingRun("^TestIntegration[G-R]", "^TestIntegrationApplicability"),
	RecordingRun("^TestIntegration[S-Z]", "^TestIntegrationApplicability"),
	RecordingRun("^TestIntegrationApplicability", ""),
}

// RecordingRun spells go test's -run and -skip patterns as one run.
func RecordingRun(run, skip string) string {
	return strings.TrimSpace("-run " + run + " -skip " + skip)
}

// Measured returns the runs that finished on the artifact, a capture lock's MeasuredAs.
func Measured(root, artifact string) ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(root, MeasuredPath))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	head, runs, _ := strings.Cut(string(raw), "\n")
	if err != nil || head != "sha256:"+artifact {
		return nil, err
	}
	return strings.FieldsFunc(runs, func(r rune) bool { return r == '\n' }), nil
}

// Unmeasured returns the recording runs still to be made on the artifact.
func Unmeasured(root, artifact string) ([]string, error) {
	done, err := Measured(root, artifact)
	return slices.DeleteFunc(slices.Clone(RecordingRuns), func(r string) bool { return slices.Contains(done, r) }), err
}

// WriteMeasured replaces the list with those of RecordingRuns that are in runs.
func WriteMeasured(root, artifact string, runs []string) error {
	lines := []string{"sha256:" + artifact}
	for _, r := range RecordingRuns {
		if slices.Contains(runs, r) {
			lines = append(lines, r)
		}
	}
	return os.WriteFile(filepath.Join(root, MeasuredPath), []byte(strings.Join(lines, "\n")+"\n"), 0o644)
}
