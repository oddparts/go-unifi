package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseImageRefRequiresADigest(t *testing.T) {
	good := "ghcr.io/oddparts/unifi-os-server@sha256:" + string(bytes.Repeat([]byte("a"), 64))
	ref, err := parseImageRef(good)
	if err != nil || ref.registry != "ghcr.io" || ref.repository != "oddparts/unifi-os-server" {
		t.Fatalf("parseImageRef(%q) = %+v, %v", good, ref, err)
	}
	for _, bad := range []string{
		"ghcr.io/oddparts/unifi-os-server:11.0.104-uos6.0.21",
		"ghcr.io/oddparts/unifi-os-server:11.0.104-uos6.0.21@sha256:" + string(bytes.Repeat([]byte("a"), 64)),
		"oddparts/unifi-os-server@sha256:" + string(bytes.Repeat([]byte("a"), 64)),
		"ghcr.io/oddparts/unifi-os-server@sha256:short",
	} {
		if _, err := parseImageRef(bad); err == nil {
			t.Errorf("parseImageRef(%q) accepted a reference that does not pin bytes", bad)
		}
	}
}

func TestLayerHasMember(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, name := range []string{"usr/lib/unifi/lib/other.jar", "usr/lib/unifi/lib/ace.jar"} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: 1, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte("x")) //nolint:errcheck
	}
	tw.Close()
	gz.Close()
	file := filepath.Join(t.TempDir(), "layer")
	if err := os.WriteFile(file, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if has, err := layerHasMember(file, ociLayerGzip, aceJarMember); err != nil || !has {
		t.Fatalf("layerHasMember = %v, %v; want true", has, err)
	}
	if has, err := layerHasMember(file, ociLayerGzip, "usr/lib/unifi/lib/missing.jar"); err != nil || has {
		t.Fatalf("layerHasMember for an absent member = %v, %v; want false", has, err)
	}
}

// A registry may answer a config or a layer with more than the manifest gives.
func TestBlobSizesAreBounded(t *testing.T) {
	config := []byte(`{"config":{}}`)
	digest := sha256Digest(config)
	for name, tc := range map[string]struct {
		size, served int
		want         string
	}{
		"as described":     {len(config), 1, ""},
		"too large to own": {maxImageConfig + 1, 1, "over the"},
		"endless answer":   {len(config), 1 << 20, "is not the"},
	} {
		sent := 0
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			manifest := fmt.Sprintf(`{"config":{"digest":%q,"size":%d}}`, digest, tc.size)
			switch {
			case r.URL.Path == "/token":
				io.WriteString(w, `{"token":"t"}`) //nolint:errcheck
			case strings.Contains(r.URL.Path, "/manifests/"):
				io.WriteString(w, manifest) //nolint:errcheck
			default:
				for range tc.served {
					n, err := w.Write(config)
					sent += n
					if err != nil {
						return
					}
				}
			}
		}))
		client := server.Client()
		ref := imageRef{registry: strings.TrimPrefix(server.URL, "https://"), repository: "o/i"}
		ref.digest = sha256Digest(fmt.Appendf(nil, `{"config":{"digest":%q,"size":%d}}`, digest, tc.size))
		_, err := imageLabels(t.Context(), client, ref, "linux/amd64")
		server.Close()
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
		if sent == tc.served*len(config) && tc.served > 1 {
			t.Errorf("%s: read all %d bytes", name, sent)
		}
	}
}

func TestFailedDownloadHidesTheSignedURL(t *testing.T) {
	for _, target := range []string{
		"https://127.0.0.1:1/blob?sig=signature", "https://127.0.0.1:1/%zz?sig=signature", "ftp://signature.invalid/",
	} {
		testFailedDownload(t, target)
	}
	if _, err := downloadArtifact(t.Context(), http.DefaultClient, "https://127.0.0.1:1/%zz?sig=signature", t.TempDir()); err == nil || strings.Contains(err.Error(), "signature") {
		t.Errorf("err = %v", err)
	}
}

func testFailedDownload(t *testing.T, target string) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", target)
		w.WriteHeader(http.StatusFound)
	}))
	defer server.Close()
	r := &registryClient{http: server.Client(), ref: imageRef{registry: strings.TrimPrefix(server.URL, "https://"), repository: "o/i"}}
	_, blobErr := r.get(t.Context(), "blobs", "sha256:00", "")
	_, downloadErr := downloadArtifact(t.Context(), server.Client(), server.URL+"/controller.deb", t.TempDir())
	tokenErr := r.authenticate(t.Context())
	for _, err := range []error{blobErr, downloadErr, tokenErr} {
		if err == nil || strings.Contains(err.Error(), "signature") {
			t.Errorf("err = %v", err)
		}
	}
}

func TestSignedDownloadNeedsAPublicLocation(t *testing.T) {
	for _, signed := range []string{"https://a.invalid/x?sig=s", "https://u:p@a.invalid/x", "https://a.invalid/%zz"} {
		if got, err := publicLocation("", signed); err == nil {
			t.Errorf("%s would be recorded as %s", signed, got)
		}
		if got, err := publicLocation("https://a.invalid/x", signed); err != nil || got != "https://a.invalid/x" {
			t.Errorf("%s with a location: %q, %v", signed, got, err)
		}
	}
	if got, err := publicLocation("", "https://a.invalid/x"); err != nil || got != "https://a.invalid/x" {
		t.Errorf("a plain URL: %q, %v", got, err)
	}
}

func TestResolvingATagHasADeadline(t *testing.T) {
	requests := 0
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requests++
		if deadline, ok := request.Context().Deadline(); !ok || time.Until(deadline) > resolveTimeout {
			t.Errorf("%s: deadline = %v, %t", request.URL.Path, deadline, ok)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})}
	if _, err := pinImage(t.Context(), client, "registry.example/a/b:1"); err != nil || requests != 2 {
		t.Errorf("%d requests, %v", requests, err)
	}
}
