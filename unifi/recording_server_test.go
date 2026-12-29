package unifi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// recordedWrite is one write the fake controller saw.
type recordedWrite struct {
	Method, Path string
	Body         []byte
}

// recordingServer answers reads from a canned table and records every
// write, so a test can assert exactly what went on the wire.
func recordingServer(t *testing.T, reads map[string]string, writeReply string) (*httptest.Server, *[]recordedWrite) {
	t.Helper()
	var seen []recordedWrite
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if handleNewStyleSetup(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			body, ok := reads[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(body))
			return
		}
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, recordedWrite{Method: r.Method, Path: r.URL.Path, Body: body})
		_, _ = w.Write([]byte(writeReply))
	}))
	t.Cleanup(srv.Close)
	return srv, &seen
}

func recordingClient(t *testing.T, srv *httptest.Server) *ApiClient {
	t.Helper()
	c, err := New(context.Background(), &Config{BaseURL: srv.URL, APIKey: "test-key"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func decodeObject(t *testing.T, raw []byte) map[string]json.RawMessage {
	t.Helper()
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("write body is not an object: %v\n%s", err, raw)
	}
	return out
}

func expectOneWrite(t *testing.T, seen []recordedWrite, method, path string) recordedWrite {
	t.Helper()
	if len(seen) != 1 {
		t.Fatalf("saw %d writes, want 1: %+v", len(seen), seen)
	}
	if seen[0].Method != method || seen[0].Path != path {
		t.Fatalf("write went to %s %s, want %s %s", seen[0].Method, seen[0].Path, method, path)
	}
	return seen[0]
}
