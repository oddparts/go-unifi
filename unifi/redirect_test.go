package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRedirectKeepsCredentialsWithTheirService(t *testing.T) {
	received := ""
	target := func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received = r.Method + " " + r.Header.Get("X-Api-Key") + " " + string(body)
	}
	plain := httptest.NewServer(http.HandlerFunc(target))
	t.Cleanup(plain.Close)
	var location string
	redirect := func(w http.ResponseWriter, r *http.Request) {
		if !handleNewStyleSetup(w, r) {
			http.Redirect(w, r, location, http.StatusTemporaryRedirect)
		}
	}
	src := httptest.NewServer(http.HandlerFunc(redirect))
	t.Cleanup(src.Close)
	srcTLS := httptest.NewTLSServer(http.HandlerFunc(redirect))
	t.Cleanup(srcTLS.Close)

	for name, tc := range map[string]struct{ from, to string }{
		"same host, other port": {src.URL, plain.URL},
		"other host":            {src.URL, strings.Replace(plain.URL, "127.0.0.1", "localhost", 1)},
		"https to http":         {srcTLS.URL, plain.URL},
	} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			t.Run(name+" "+method, func(t *testing.T) {
				received, location = "", tc.to
				c := apiKeyClient(t, Config{BaseURL: tc.from, AllowInsecure: true})
				waits := recordWaits(c)

				err := c.Do(context.Background(), method, "x", map[string]string{"a": "b"}, nil)
				if !errors.Is(err, errUnsafeRedirect) {
					t.Errorf("err = %v", err)
				}
				if received != "" {
					t.Errorf("target received %q", received)
				}
				if len(*waits) != 0 {
					t.Errorf("retried: %v", *waits)
				}
			})
		}
	}
}

func TestReadIsRedirectedWithinTheController(t *testing.T) {
	srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/moved" {
			http.Redirect(w, r, "/moved", http.StatusTemporaryRedirect)
			return
		}
		_, _ = fmt.Fprintf(w, "[%q]", r.Header.Get("X-Api-Key"))
	})
	var got json.RawMessage
	err := apiKeyClient(t, Config{BaseURL: srv.URL}).Do(context.Background(), http.MethodGet, "x", nil, &got)
	if err != nil || string(got) != `["test-key"]` {
		t.Errorf("got %s, %v", got, err)
	}
}

// A 307 and a 308 keep the method and the body.
func TestWriteIsNotSentToARedirect(t *testing.T) {
	for _, status := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		for _, method := range []string{http.MethodPost, http.MethodPut} {
			first, moved := 0, 0
			srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/login" {
					moved++
					return
				}
				first++
				http.Redirect(w, r, "/login", status)
			})
			err := apiKeyClient(t, Config{BaseURL: srv.URL}).Do(context.Background(), method, "x", "body", nil)
			if !errors.Is(err, errRedirectedWrite) || !errors.Is(err, ErrOutcomeUnknown) || first != 1 || moved != 0 {
				t.Errorf("%s %d: err = %v after %d requests and %d at the destination", method, status, err, first, moved)
			}
		}
	}
}

func TestOriginComparesEffectivePorts(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		same bool
	}{
		{"https://Unifi", "https://unifi:443/x", true},
		{"http://[::1]", "http://[::1]:80", true},
		{"https://unifi", "https://unifi:8443", false},
		{"http://unifi:443", "https://unifi:443", false},
	} {
		a, _ := url.Parse(tc.a)
		b, _ := url.Parse(tc.b)
		if got := origin(a) == origin(b); got != tc.same {
			t.Errorf("%s and %s: same = %v", tc.a, tc.b, got)
		}
	}
}

// net/http follows a 301, 302 or 303 with a GET, whose answer says nothing
// about the write.
func TestRedirectedWriteIsNotFollowedOrRepeated(t *testing.T) {
	for _, status := range []int{http.StatusServiceUnavailable, http.StatusUnauthorized, http.StatusOK} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var f console
			c := f.client(t)
			recordWaits(c)
			posts, gets := 0, 0
			f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method == http.MethodPost {
					posts++
					http.Redirect(w, r, "/done", http.StatusSeeOther)
					return true
				}
				gets++
				w.WriteHeader(status)
				_, _ = io.WriteString(w, loginRequiredBody)
				return true
			}
			err := c.PowerCyclePort(context.Background(), "default", "00:00:5e:00:53:01", 1)
			if err == nil || !strings.Contains(err.Error(), "redirect") {
				t.Errorf("err = %v", err)
			}
			if posts != 1 || gets != 0 {
				t.Errorf("%d POSTs and %d GETs, want one POST", posts, gets)
			}
		})
	}
}

func TestRedirectErrorHidesTheTarget(t *testing.T) {
	for _, location := range []string{
		"/login?ticket=synthetic-secret", "http://user:synthetic-secret@other.invalid/login?ticket=synthetic-secret",
		"/login#synthetic-secret", "http://[synthetic-secret",
	} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			if method == http.MethodGet && strings.HasPrefix(location, "/") {
				continue // followed
			}
			var logged strings.Builder
			srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Location", location)
				w.WriteHeader(http.StatusFound)
			})
			c := apiKeyClient(t, Config{BaseURL: srv.URL})
			recordWaits(c)
			c.c.logger = log.New(&logged, "", 0)
			err := c.Do(context.Background(), method, "x", nil, nil)
			readable := !strings.Contains(location, "[")
			if err == nil || readable && !errors.Is(err, errRedirectedWrite) && !errors.Is(err, errUnsafeRedirect) {
				t.Errorf("%s %s: err = %v", method, location, err)
			}
			if text := fmt.Sprint(err, logged.String()); strings.Contains(text, "synthetic-secret") {
				t.Errorf("%s %s: leaked in %s", method, location, text)
			}
		}
	}
}

// recordedLog keeps what a client logs, at every level.
type recordedLog struct{ strings.Builder }

func (l *recordedLog) add(msg string, kv ...any) { fmt.Fprintln(l, append([]any{msg}, kv...)...) }

func (l *recordedLog) Error(msg string, kv ...any) { l.add(msg, kv...) }
func (l *recordedLog) Info(msg string, kv ...any)  { l.add(msg, kv...) }
func (l *recordedLog) Debug(msg string, kv ...any) { l.add(msg, kv...) }
func (l *recordedLog) Warn(msg string, kv ...any)  { l.add(msg, kv...) }

func TestRefusalThatRepeatsTheQueryIsRedacted(t *testing.T) {
	const secret = "synthetic/secret"
	raw := url.QueryEscape(secret)
	for _, body := range []string{
		`{"message":"invalid ticket ` + secret + `, enabled must be true"}`,
		`{"code":"api.err.` + secret + `"}`, "no ticket " + secret + ", enabled must be true", "no page at /x?ticket=" + raw,
	} {
		for _, path := range []string{"x", "moved"} {
			c := apiKeyClient(t, Config{BaseURL: scripted(t, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/moved") {
					http.Redirect(w, r, "/x", http.StatusFound)
					return
				}
				answer(http.StatusBadRequest, body)(w)
			}).URL})
			err := c.Do(context.Background(), http.MethodGet, path+"?enabled=true&ticket="+raw, nil, nil)
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v", err)
			}
			text := fmt.Sprint(err, apiErr.Code, apiErr.Body)
			if strings.Contains(text, secret) || strings.Contains(text, raw) || strings.Contains(body, "true") && !strings.Contains(text, "true") {
				t.Errorf("%s answered %s: %s", path, body, text)
			}
		}
	}
}

// withoutHost is err without c's address, whose port can hold any digits.
func withoutHost(c *ApiClient, err error) string {
	return strings.ReplaceAll(err.Error(), c.baseURL.Host, "")
}

func TestRefusalThatRepeatsAShortQueryCredentialIsRedacted(t *testing.T) {
	for _, tc := range []struct{ query, secret string }{
		{"pin=4821", "4821"}, {"password=abcd", "abcd"}, {"%70in=731", "731"}, {"q=4821", "4821"},
	} {
		c, _ := answering(t, http.StatusBadRequest, `{"message":"invalid `+tc.secret+`, enabled must be true"}`)
		err := c.Do(context.Background(), http.MethodGet, "x?enabled=true&"+tc.query, nil, nil)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || strings.Contains(withoutHost(c, err)+apiErr.Message, tc.secret) || !strings.Contains(apiErr.Message, "must be true") {
			t.Errorf("%s: err = %v", tc.query, err)
		}
	}
}

// Body holds an answer without a message, encoded again with a&b as a\u0026b.
func TestShortQueryCredentialIsRedactedFromTheBody(t *testing.T) {
	c, _ := answering(t, http.StatusBadRequest, `{"detail":"invalid password a&b"}`)
	err := c.Do(context.Background(), http.MethodGet, "x?password=a%26b", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !strings.Contains(apiErr.Body, "invalid password [redacted]") || strings.Contains(err.Error(), `a\u0026b`) {
		t.Errorf("err = %v", err)
	}
}

// A path given to Do and a base URL can carry a credential in any of these parts.
func TestURLsAreLoggedWithoutCredentials(t *testing.T) {
	const secret = "synthetic-secret"
	for name, respond := range map[string]func(http.ResponseWriter){
		"success": answer(http.StatusOK, "{}"), "refusal": answer(http.StatusBadRequest, "{}"),
		"outage": answer(http.StatusBadGateway, ""), "not JSON": answer(http.StatusOK, "<html>"), "lost": hangUp,
	} {
		srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("ticket") != secret {
				t.Errorf("%s was sent without its query", r.URL.Path)
			}
			respond(w)
		})
		var log recordedLog
		c := apiKeyClient(t, Config{BaseURL: srv.URL, Logger: &log})
		recordWaits(c)
		err := c.Do(context.Background(), http.MethodGet, "api/thing?ticket="+secret+"#"+secret, nil, nil)
		if (err == nil) != (name == "success") || !strings.Contains(log.String(), "/api/thing") {
			t.Errorf("%s: err = %v, logged %s", name, err, log.String())
		}
		if out := fmt.Sprint(err, log.String()); strings.Contains(out, secret) {
			t.Errorf("%s: %s", name, out)
		}
	}

	base := "https://" + secret + ":" + secret + "@192.0.2.1/x?ticket=" + secret + "#" + secret
	c := apiKeyClient(t, Config{BaseURL: scripted(t, func(w http.ResponseWriter, _ *http.Request) { answer(http.StatusOK, "{}")(w) }).URL})
	raw, _ := json.Marshal(Config{BaseURL: base})
	prints := []any{Config{BaseURL: base}, string(raw)}
	for _, bad := range []string{
		"https://u:" + secret + "/x@192.0.2.1", "https://" + base[8:8+len(secret)] + "%zz/?" + secret,
		"https://192.0.2.1/api?ticket=" + secret,
	} {
		prints = append(prints, c.setBaseURL(bad), c.Do(context.Background(), http.MethodGet, bad, nil, nil),
			c.do(context.Background(), http.MethodGet, "api/%zz?"+secret, nil, nil))
	}
	_ = c.setBaseURL(base)
	prints = append(prints, c)
	for i, p := range prints {
		if out := fmt.Sprint(p); out == "<nil>" || strings.Contains(out, secret) {
			t.Errorf("%d: %s", i, out)
		}
	}
}
