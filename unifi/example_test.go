package unifi_test

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/unifi"
)

func Example() {
	ctx := context.Background()
	client, err := unifi.New(ctx, &unifi.Config{
		BaseURL: os.Getenv("UNIFI_API"), // https://192.168.1.1
		APIKey:  os.Getenv("UNIFI_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	wlans, err := client.ListWLAN(ctx, "default")
	if err != nil {
		log.Fatal(err)
	}
	for _, wlan := range wlans {
		if wlan.Name == nil || *wlan.Name != "guest" {
			continue
		}
		// Only the fields set here are sent. The controller keeps the rest.
		_, err := client.PatchWLAN(ctx, "default", wlan.ID, &unifi.WLANPatch{
			Enabled:         unifi.Set(false),
			ScheduleEnabled: unifi.Set(false),
		})
		if err != nil {
			log.Fatal(err)
		}
	}
}

func TestReadmeQuickStart(t *testing.T) {
	mainBody := func(file, start string) string {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, _ := strings.Cut(string(b), start)
		body, _, ok := strings.Cut(rest, "\n}\n")
		if !ok {
			t.Fatalf("no %q in %s", start, file)
		}
		return body
	}
	if readme := mainBody("../README.md", "func main() {\n"); readme != mainBody("example_test.go", "func Example() {\n") {
		t.Error("the README quick start is not the body of Example")
	}

	var wrote string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			b, _ := io.ReadAll(r.Body)
			wrote += r.URL.Path + " " + string(b)
		}
		_, _ = io.WriteString(w, `{"meta":{"rc":"ok"},"data":[{"_id":"1","name":"guest"}]}`)
	}))
	defer srv.Close()
	t.Setenv("UNIFI_API", srv.URL)
	t.Setenv("UNIFI_API_KEY", "test-key")
	Example()
	if want := `/proxy/network/api/s/default/rest/wlanconf/1 {"enabled":false,"schedule_enabled":false}`; wrote != want {
		t.Errorf("wrote %s, want %s", wrote, want)
	}
}
