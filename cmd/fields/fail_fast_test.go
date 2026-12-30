package main

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/capturelock"
)

func TestProcessJSONFailsOnADefinitionItCannotType(t *testing.T) {
	r := NewResource("Thing", "thing")
	require.ErrorContains(t, r.processJSON([]byte(`{"good": "", "bad": 1}`)), "Thing.bad")
}

func TestReadFieldDocsFailsOnAnUnparsableDocument(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Broken.json"), []byte(`{`), 0o644))
	_, err := readFieldDocs(dir)
	require.ErrorContains(t, err, "Broken.json")
}

func TestOverrideNamingNoFieldFails(t *testing.T) {
	r := NewResource("Thing", "thing")
	err := r.applyOverrideToType("Thing", resourceOverride{Field: map[string]fieldOverride{"gone": {Type: "string"}}})
	require.ErrorContains(t, err, "Thing.gone matches no schema field")
}

func TestExtractSchemasNeedsSensitiveMetadata(t *testing.T) {
	files := defsJarFiles()
	delete(files, "sensitive_metadata.json")
	jar := filepath.Join(t.TempDir(), "defs.jar")
	require.NoError(t, os.WriteFile(jar, buildZip(t, files), 0o644))
	restoreMin := minFieldFiles
	minFieldFiles = 1
	t.Cleanup(func() { minFieldFiles = restoreMin })

	err := extractSchemas(jar, t.TempDir(), t.TempDir(), t.TempDir(), nil)
	require.ErrorContains(t, err, "sensitive_metadata.json not found")
}

func TestImageLayerMemberThatCannotBeWrittenFails(t *testing.T) {
	var layer bytes.Buffer
	tw := tar.NewWriter(&layer)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: aceJarPath, Mode: 0o644, Size: 1, Typeflag: tar.TypeReg}))
	_, err := tw.Write([]byte("x"))
	require.NoError(t, err)
	require.NoError(t, tw.Close())

	err = captureTarMembers(tar.NewReader(&layer), filepath.Join(t.TempDir(), "absent"), &artifacts{})
	require.Error(t, err)
	require.NotErrorIs(t, err, errNotTar)

	err = captureTarMembers(tar.NewReader(bytes.NewReader(bytes.Repeat([]byte("x"), 1024))), t.TempDir(), &artifacts{})
	require.ErrorIs(t, err, errNotTar)
}

func TestUnknownVerbFails(t *testing.T) {
	err := checkVerbs(map[string]resourceOverride{"Thing": {HandWritten: []string{"Delete"}}})
	require.ErrorContains(t, err, `[Thing] names an unknown verb "Delete"`)
}

func TestLockVerificationWaitsForTheMeasurements(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "schemas"), 0o755))
	require.ErrorContains(t, requireMeasured(root, "a"), "still to record", "no record is no proof")
	require.NoError(t, behavior.WriteMeasured(root, "a", behavior.RecordingRuns[1:]))
	require.ErrorContains(t, requireMeasured(root, "a"), "still to record:\n  -run ^TestIntegration[A-F]")
	require.NoError(t, behavior.WriteMeasured(root, "a", behavior.RecordingRuns))
	require.NoError(t, requireMeasured(root, "a"))
	require.ErrorContains(t, requireMeasured(root, "b"), "still to record", "the runs were made on another artifact")

	lock := capturelock.Lock{
		Controller: capturelock.Controller{Build: "v12.0.1+atag-12.0.1-40000", UOSVersion: "6.1.0-2"},
		Source:     capturelock.Source{SHA256: "a"},
	}
	require.NoError(t, behavior.WriteMeasured(root, lock.MeasuredAs(), behavior.RecordingRuns))
	require.NoError(t, requireMeasured(root, lock.MeasuredAs()))
	lock.Controller.UOSVersion = "6.1.0-3"
	require.ErrorContains(t, requireMeasured(root, lock.MeasuredAs()), "still to record", "same layer, another UniFi OS revision")
}
