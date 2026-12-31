package unifi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// The controller repeats every credential a request carried, in each kind of
// answer.
func TestErrorsNeverCarryCredentials(t *testing.T) {
	const password, passphrase, urlPassword = `synthetic"pw`, "synthetic-psk", "synthetic-url-pw"
	const token, cookie, apiKey = "synthetic-token", "synthetic-cookie", "synthetic-key"

	var status int
	var body string
	refuseLogin := false
	srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == loginPathNew && !refuseLogin {
			w.Header().Set("X-Csrf-Token", token)
			http.SetCookie(w, &http.Cookie{Name: "TOKEN", Value: cookie, Path: "/"})
			return
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})
	base := strings.Replace(srv.URL, "http://", "http://user:"+urlPassword+"@", 1)
	check := func(what string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: no error", what)
			return
		}
		text := err.Error()
		if apiErr, ok := errors.AsType[*APIError](err); ok {
			text += fmt.Sprint(apiErr.RC, apiErr.Code, apiErr.Message, apiErr.Body, apiErr.Path)
		}
		if strings.Contains(text, "synthetic") {
			t.Errorf("%s leaks: %s", what, text)
		}
	}
	answers := func(secrets ...string) map[string]string {
		quoted, _ := json.Marshal(strings.Join(secrets, " "))
		return map[string]string{
			"v1":    fmt.Sprintf(`{"meta":{"rc":"error","msg":%s}}`, quoted),
			"v2":    fmt.Sprintf(`{"code":%s,"message":%[1]s}`, quoted),
			"JSON":  fmt.Sprintf(`{"detail":%s}`, quoted),
			"plain": strings.Join(secrets, " "),
		}
	}

	withPassword := &Config{BaseURL: base, Username: "admin", Password: password, IncludeRequestBodyInErrors: true}
	withKey := &Config{BaseURL: base, APIKey: apiKey, IncludeRequestBodyInErrors: true}
	for _, tc := range []struct {
		cfg     *Config
		secrets []string
	}{
		{withPassword, []string{password, passphrase, urlPassword, token, cookie}},
		{withKey, []string{passphrase, urlPassword, apiKey}},
	} {
		status = http.StatusOK
		c, err := New(context.Background(), tc.cfg)
		if err != nil {
			t.Fatal(err)
		}
		var what string
		for what, body = range answers(tc.secrets...) {
			for _, status = range []int{http.StatusBadRequest, http.StatusNotFound, http.StatusUnauthorized} {
				err := c.Do(context.Background(), http.MethodPost, "api/thing", map[string]string{"x_passphrase": passphrase}, nil)
				check(fmt.Sprint(what, " ", status), err)
			}
		}
	}
	refuseLogin = true
	var what string
	for what, body = range answers(password, urlPassword) {
		_, err := New(context.Background(), withPassword)
		check("login "+what, err)
	}

	status, body = http.StatusOK, "not JSON"
	c, err := New(context.Background(), withKey)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	check("decode", c.Do(context.Background(), http.MethodGet, "api/thing", nil, &out))
	c.c.retryMax = 0
	srv.Close()
	check("transport", c.Do(context.Background(), http.MethodGet, "api/thing", nil, nil))

	for _, bad := range []string{
		"http://user:" + urlPassword + "@host:port",
		"http://user:" + urlPassword + "@host/api",
	} {
		_, err := New(context.Background(), &Config{BaseURL: bad, APIKey: apiKey})
		check(bad, err)
	}
	c, err = New(context.Background(), &Config{BaseURL: srv.URL, APIKey: apiKey + "\n"})
	if err != nil {
		t.Fatal(err)
	}
	check("unsendable key", c.VersionErr())
}

func TestErrorsHideRotatedCredentials(t *testing.T) {
	n := 0
	srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
		n++
		token, cookie := fmt.Sprint("synthetic-token-", n), fmt.Sprint("synthetic-cookie-", n)
		w.Header().Set("X-Csrf-Token", token)
		http.SetCookie(w, &http.Cookie{Name: "TOKEN", Value: cookie, Path: "/"})
		if r.URL.Path != loginPathNew {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, token, " ", cookie, r.Header)
		}
	})
	c, err := New(context.Background(), &Config{BaseURL: srv.URL, Username: "admin", Password: "synthetic-pw"})
	if err != nil {
		t.Fatal(err)
	}
	var apiErr *APIError
	err = c.Do(context.Background(), http.MethodGet, "api/thing", nil, nil)
	if !errors.As(err, &apiErr) || !strings.Contains(apiErr.Body, "Csrf") || strings.Contains(apiErr.Body, "synthetic") {
		t.Errorf("err = %v, body = %s", err, apiErr.Body)
	}
}

func TestPrintingHidesCredentials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !handleNewStyleSetup(w, r) {
			w.Header().Set("X-Csrf-Token", "synthetic-token")
		}
	}))
	defer srv.Close()
	cfg := Config{
		BaseURL:  strings.Replace(srv.URL, "http://", "http://user:synthetic-url-pw@", 1),
		Username: "admin", Password: "synthetic-pw",
	}
	c, err := New(context.Background(), &cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfg.APIKey = "synthetic-key"

	encoded, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	printed := []string{string(encoded)}
	for _, v := range []any{cfg, &cfg, c, struct{ *ApiClient }{c}} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
			printed = append(printed, fmt.Sprintf(verb, v))
		}
	}
	for _, text := range printed {
		if strings.Contains(text, "synthetic") {
			t.Errorf("leaks: %s", text)
		}
	}
	if !strings.Contains(string(encoded), `"Username":"admin"`) || cfg.Password != "synthetic-pw" {
		t.Errorf("encoded = %s, password = %q", encoded, cfg.Password)
	}
}

// The controller repeats these as text whatever type they were sent as.
func TestErrorsHideSecretsOfEveryTypeAndPlace(t *testing.T) {
	const pin, longPin, wep, list = "4821", "73914826", "synthetic-wep", "synthetic-in-a-list"
	srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"meta":{"rc":"error","msg":"bad %s %s %s %s","validationError":{"field":"f %[1]s %[3]s","pattern":"p %[2]s %[4]s"}}}`,
			pin, longPin, wep, list)
	})
	c := apiKeyClient(t, Config{BaseURL: srv.URL, IncludeRequestBodyInErrors: true})
	err := c.Do(context.Background(), http.MethodPut, "api/thing", map[string]any{
		"lte_sim_pin": 4821, "x_sim_pin": 73914826, "x_wep": wep, "vlan": 50,
		"auth_tokens": []any{list, map[string]any{"value": list}},
	}, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Validation == nil {
		t.Fatalf("err = %v", err)
	}
	text := withoutHost(c, err) + apiErr.Validation.Field + apiErr.Validation.Pattern
	for _, secret := range []string{pin, longPin, wep, list} {
		if strings.Contains(text, secret) {
			t.Errorf("%s leaks: %s", secret, text)
		}
	}
	if !strings.Contains(text, `"vlan":50`) {
		t.Errorf("the payload lost a plain number: %s", text)
	}
}

// The controller's own list of sensitive fields has none of these.
func TestErrorsHideCredentialsTheControllerDoesNotList(t *testing.T) {
	const secret = "synthetic-credential"
	for _, field := range []string{
		"community", "device_auth", "frr_bgpd_config", "openvpn_configuration", "x_authorize_transactionkey", "x_ippay_terminalid",
		"x_merchantwarrior_apikey", "x_paypal_signature", "x_quickpay_apikey",
		"x_external_authorization_url", "x_guest_data_webhook_url",
	} {
		for _, body := range []string{"{}", `{"meta":{"rc":"error","msg":"bad ` + secret + `"}}`} {
			c := apiKeyClient(t, Config{
				BaseURL: scripted(t, func(w http.ResponseWriter, _ *http.Request) { answer(http.StatusBadRequest, body)(w) }).URL, IncludeRequestBodyInErrors: true,
			})
			err := c.Do(context.Background(), http.MethodPut, "x", map[string]any{field: secret}, nil)
			if err == nil || strings.Contains(err.Error(), secret) || !strings.Contains(err.Error(), field) {
				t.Errorf("%s answered %s: err = %v", field, body, err)
			}
		}
	}
}

func TestErrorsHideTheKeyOfAnOSPFInterface(t *testing.T) {
	for key, plain := range map[string]string{"synthetic-md5": "synthetic-plain", "abcd": "731", "é1": "b$"} {
		t.Run(key, func(t *testing.T) { testOSPFKeys(t, key, plain) })
	}
}

func testOSPFKeys(t *testing.T, key, plain string) {
	srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"meta":{"rc":"error","msg":"bad %s %s"}}`, key, plain)
	})
	c := apiKeyClient(t, Config{BaseURL: srv.URL, IncludeRequestBodyInErrors: true})
	_, err := c.CreateOSPFRouter(context.Background(), "default", &OSPFRouter{Interfaces: []OSPFRouterInterfaces{{
		Md5AuthenticationKeys:      []OSPFRouterMd5AuthenticationKeys{{ID: new(int64(1)), Key: new(key)}},
		PlainTextAuthenticationKey: new(plain),
	}}})
	if err == nil || strings.Contains(withoutHost(c, err), key) || strings.Contains(withoutHost(c, err), plain) {
		t.Errorf("err = %v", err)
	}
	if !strings.Contains(err.Error(), "md5_authentication_keys") {
		t.Errorf("the error does not carry the request: %v", err)
	}
}

func TestEncodingErrorHidesTheURLPassword(t *testing.T) {
	srv := scripted(t, func(http.ResponseWriter, *http.Request) {})
	c := apiKeyClient(t, Config{BaseURL: strings.Replace(srv.URL, "http://", "http://user:synthetic-url-pw@", 1)})
	bad := func() (any, error) { return math.NaN(), nil }
	for name, err := range map[string]error{
		"Do":      c.Do(context.Background(), http.MethodPost, "x", math.NaN(), nil),
		"DoFresh": c.DoFresh(context.Background(), http.MethodPut, "x", bad, nil),
	} {
		if err == nil || strings.Contains(err.Error(), "synthetic") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestShortSecretKeepsTheWordsAroundIt(t *testing.T) {
	const text = `api.err.BadKey: "a" at area a, 1, 10 and a_b`
	const want = `api.err.BadKey: "[redacted]" at area [redacted], [redacted], 10 and a_b`
	if got := redactText(text, []string{"a", "1", ""}); got != want {
		t.Errorf("got %s", got)
	}
	if got := redactText("caféteria café", []string{"café"}); got != "caféteria [redacted]" {
		t.Errorf("got %s", got)
	}
}

// Every secret in every place of a request, against every kind of answer that
// repeats it.
func TestNoErrorHoldsASecretInAnySpelling(t *testing.T) {
	type sent struct {
		path    string
		body    map[string]any
		secrets []string // the first is what the answer repeats
	}
	cases := map[string]sent{}
	for name, secret := range map[string]string{
		"short": "x7Q", "long": "synthetic-pw", "ampersand": "a&b<", "quote": `q"\z`, "newline": "neighbor synthetic-a\n password synthetic-b\n",
		"PIN": "4821", "not ASCII": "é1/", "slash": "synthetic/pw",
	} {
		cases[name+" field"] = sent{"x", map[string]any{"x_password": secret}, []string{secret}}
		cases[name+" query"] = sent{"x?enabled=true&p%61ssword=" + url.QueryEscape(secret), nil, []string{secret, url.QueryEscape(secret)}}
		feed := "//feeds.example/my list?format=text&token=" + url.QueryEscape(secret) + "\n"
		cases[name+" feed query"] = sent{"x", map[string]any{"url": feed}, []string{secret, url.QueryEscape(secret)}}
		escaped := url.UserPassword("u", secret).String()[2:]
		cases[name+" userinfo"] = sent{"x", map[string]any{"url": " https://u:" + escaped + "@feeds.example/my list"}, []string{secret, escaped}}
	}
	const webhook = "https://hooks.example/services/synthetic-path?format=compact"
	for name, repeated := range map[string]string{
		"whole": webhook, "without query": "https://hooks.example/services/synthetic-path", "path": "/services/synthetic-path", "end": "synthetic-path",
	} {
		cases["webhook "+name] = sent{"x", map[string]any{"x_guest_data_webhook_url": webhook}, []string{repeated, "synthetic-path"}}
	}
	for name, raw := range map[string]string{
		"bad escape":    "https://u:synthetic%zz@feeds.example/x?%zz",
		"token as user": "//synthetic%zz@feeds.example", "nameless": "https://feeds.example/x?synthetic%zz", "second URL": "https://a.example/ https://u:synthetic%zz@b.example",
		"inner space":    "https://feeds.example/x?token=synthetic%zz synthetic%zz",
		"nameless first": "https://feeds.example/list?synthetic%zz&format=text", "empty name": "https://feeds.example/list?=synthetic%zz",
		"space after": "https://feeds.example/my list?token=synthetic%zz&format=text more", "no scheme": "feeds.example/x?sig=synthetic%zz#top",
	} {
		cases["URL with "+name] = sent{"x", map[string]any{"url": raw}, []string{"synthetic%zz"}}
	}
	for raw, secret := range map[string]string{
		"https://u:synthetic/?%zz@feeds.example": "synthetic/?%zz", "https://u:7synthetic/pass@feeds.example/x": "7synthetic/pass",
		"https://synthetic:x@feeds.example/x": "synthetic", "https://u:synthetic a@feeds.example": "synthetic a",
		"https://feeds.example/list?c3ludGhldGljLXRva2VuIQ==":            "c3ludGhldGljLXRva2VuIQ",
		"https://u:synthetic-1@feeds.example/list?owner=ops@example.org": "synthetic-1", "https://u:synthetic-2@feeds.example/@team/list": "synthetic-2",
		"feeds.example?token=synthetic-3": "synthetic-3", "feeds.example?synthetic-4": "synthetic-4", "u:synthetic-5@feeds.example": "synthetic-5",
		"?synthetic-6": "synthetic-6", "https://feeds.example/x?next=token%253Dsynthetic_7": "synthetic_7",
		"https://feeds.example/x?next=https%253A%252F%252Fu%253Asynthetic-8%2540b.example": "synthetic-8",
	} {
		cases[raw] = sent{"x", map[string]any{"url": raw}, []string{secret}}
	}
	cases["ticket with an escape"] = sent{"x?next=%2Fimport%3Furl%3D%252Ffeed%253Fticket%253DabC%25252BDEfg", nil, []string{"abC+DEfg"}}
	escaped := map[string]any{"x_guest_data_webhook_url": "https://hooks.example/services/synthetic%2Bpath?format=compact"}
	cases["webhook decoded"] = sent{"x", escaped, []string{"/services/synthetic+path", "synthetic+path", "synthetic%2Bpath"}}
	cases["webhook with a fragment"] = sent{"x", map[string]any{"x_guest_data_webhook_url": "https://hooks.example/synthetic-path#top"}, []string{"synthetic-path"}}
	const line = "neighbor 192.0.2.10 password synthetic-secret"
	cases["line of a configuration"] = sent{"x", map[string]any{"frr_bgpd_config": "router bgp 65000\n " + line + "\n"}, []string{line}}

	for name, tc := range cases {
		for _, repeated := range []string{tc.secrets[0], fmt.Sprint(tc.body["url"], tc.body["x_guest_data_webhook_url"], "\n", tc.secrets[0])} {
			quoted, _ := json.Marshal("unable to use:\n" + repeated + " today")
			twice, _ := json.Marshal(string(quoted))
			for kind, body := range map[string]string{
				"nothing": "{}", "v1": `{"meta":{"rc":"error","msg":` + string(quoted) + `}}`, "v2": `{"code":"api.err.X","message":` + string(quoted) + `}`,
				"validation": `{"meta":{"rc":"error","validationError":{"field":` + string(quoted) + `,"pattern":` + string(quoted) + `}}}`,
				"other JSON": `{"detail":[` + string(quoted) + `],` + string(quoted) + `:1}`, "JSON in JSON": `{"detail":` + string(twice) + `}`,
				"text": "unable to use:\n" + repeated + " today", "cut off": `{"detail":` + string(quoted),
			} {
				for _, attach := range []bool{false, true} {
					t.Run("", func(t *testing.T) { // which closes the server
						c, _ := answering(t, http.StatusBadRequest, body)
						c.includeRequestBodyInErrors = attach
						err := c.Do(context.Background(), http.MethodPut, tc.path, tc.body, nil)
						var apiErr *APIError
						if !errors.As(err, &apiErr) {
							t.Fatalf("err = %v", err)
						}
						text := withoutHost(c, err) + "\n" + apiErr.Code + "\n" + apiErr.Message + "\n" + apiErr.Body
						if v := apiErr.Validation; v != nil {
							text += "\n" + v.Field + "\n" + v.Pattern
						}
						once, _ := unescape(text)
						decoded, _ := unescape(once)
						for _, secret := range tc.secrets {
							for _, line := range strings.Split(strings.TrimSpace(secret), "\n") {
								if s := fmt.Sprint(text, once, decoded); strings.Contains(s, strings.TrimSpace(line)) {
									t.Errorf("%s, answered with %s, attached %t: %q in %s", name, kind, attach, line, text)
								}
							}
						}
						if kind != "nothing" && !strings.Contains(text, "unable to") || attach && tc.body != nil && !strings.Contains(text, "payload: {") {
							t.Errorf("%s, answered with %s, attached %t: too much is hidden: %s", name, kind, attach, text)
						}
					})
				}
			}
		}
	}
}

func TestPiecesDecodesNoMoreThanItsLimit(t *testing.T) {
	total := 0
	text := "?a=%" + strings.Repeat("25", 50_000)
	for _, part := range pieces(text) {
		total += len(part)
	}
	if total > 70*len(text) {
		t.Errorf("%d bytes from %d", total, len(text))
	}
}

// Addresses from random parts, in the request, in the answer, or in both. No
// part of a password or a token may be in the error, however it was spelled.
func TestNoErrorHoldsAPartOfARandomAddress(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	pick := func(from ...string) string { return from[rnd.IntN(len(from))] }
	words := func(n int, between ...string) string {
		var out strings.Builder
		for i := range n {
			if i > 0 {
				out.WriteString(pick(between...))
			}
			for range 1 + rnd.IntN(9) {
				out.WriteString(pick(strings.Split("abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ0123456789", "")...))
			}
		}
		return out.String()
	}
	decode := func(s string) string {
		if plain, err := url.PathUnescape(s); err == nil {
			return plain
		}
		return s
	}
	asJSON := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	for n := range 5000 {
		inRequest := rnd.IntN(3) > 0
		between := []string{":", "/", "@", "?", "#", "&", "=", "%3A", "%2F", "%40", "%3F", "%25", "%zz", "%26", "%2B", "%252B", "-", "+", ".", "%C3%A9"}
		if inRequest { // a space or a quote ends the address in an answer
			between = append(between, " ", `"`, "%20", "%22", `\`, `\n`, "\n", "é")
		}
		password, token := words(1+rnd.IntN(4), between...), words(1+rnd.IntN(4), between...)
		address := pick("https://", "http://", "//", "")
		if rnd.IntN(3) > 0 {
			address += pick(words(1)+":", ":", "") + password + "@"
		} else {
			password = ""
		}
		address += pick("feeds.example", "h", "192.0.2.1:8443", "") + pick("", "/", "/a/b", "/@team")
		mark := pick("?", "?t=", "?a=1&t=", "?a=o@example.org&t=", "?=", "?a&", "#")
		if address == "" {
			mark = "?" // "#1" is an ordinary word
		}
		address += mark + token + pick("", "=", "==", "&b=2", "#top")
		for range rnd.IntN(5) {
			address = pick("https://proxy.example/x?next=", "?a=1&next=") + url.QueryEscape(address)
		}
		request := `{"name":"x"}`
		quotes := []string{address}
		if inRequest {
			request = `{"url":` + asJSON(address) + `}`
			quotes = append(quotes, password, token, "nothing")
		}
		quoted := pick(quotes...)
		if rnd.IntN(2) == 0 {
			quoted = decode(quoted)
		}
		message := "unable to use " + quoted + " today"
		answer := pick(`{"meta":{"rc":"error","msg":`+asJSON(message)+`}}`, `{"code":"api.err.X","message":`+asJSON(message)+`}`,
			`{"detail":`+asJSON(asJSON(message))+`}`, `{"detail":`+asJSON(message), message)

		secrets := payloadSecrets([]byte(request))
		err := decodeAPIError([]byte(answer), secrets)
		text := fmt.Sprint(err.Code, " ", err.Message, " ", err.Body, " ", redactBody([]byte(request), secrets))
		once, _ := unescape(text)
		twice, _ := unescape(once)
		text = fmt.Sprint(text, once, twice)
		for _, secret := range []string{password, token, decode(password), decode(token)} {
			for _, part := range strings.FieldsFunc(secret, func(r rune) bool { return strings.ContainsRune(":/@?#&= \n\"\\", r) }) {
				if len(part) >= 5 && strings.Contains(text, part) {
					t.Fatalf("case %d: %q of %q, answered %s: %s", n, part, address, answer, text)
				}
			}
		}
	}
}

// The client decides by some codes, and a secret can be a part of one.
func TestErrorsKeepTheirTypeWhenASecretIsAPartOfTheCode(t *testing.T) {
	for _, user := range []string{"api", "err", "error"} {
		for body, want := range map[string]error{
			`{"code":"` + codeNoHotspotZone + `"}`:                      ErrOutcomeUnknown,
			`{"code":"` + codeLoginRequired + `","message":"api"}`:      ErrLoginRequired,
			`{"meta":{"rc":"error","msg":"` + codeLoginRequired + `"}}`: ErrLoginRequired,
		} {
			srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) { answer(http.StatusNotFound, body)(w) })
			c := apiKeyClient(t, Config{BaseURL: strings.Replace(srv.URL, "//", "//"+user+":synthetic-pw@", 1)})
			if _, err := c.CreateFirewallZone(context.Background(), "default", &FirewallZone{Name: new("lab")}); !errors.Is(err, want) {
				t.Errorf("user %s, answered %s: err = %v", user, body, err)
			}
		}
	}
}

// A secret can be any part of a code. It is hidden, and callers still see the code.
func TestHasCodeWhenASecretIsAPartOfTheCode(t *testing.T) {
	for _, tc := range []struct{ request, answer, code, message string }{
		{`{"lte_sim_pin":4821}`, `{"code":"api.err.InvalidValue","message":"api.err.4821"}`, "api.err.InvalidValue", "api.err.InvalidValue: api.err.[redacted]"},
		{`{"x_password":"x7Q"}`, `{"meta":{"rc":"error","msg":"api.err.x7Q"}}`, "api.err.x7Q", "api.err.[redacted]"},
		{`{"note":"https://tickets.example/search?q=MacUsed"}`, `{"meta":{"rc":"error","msg":"api.err.MacUsed"}}`, "api.err.MacUsed", "api.err.[redacted]"},
		{`{"note":"api@example.org"}`, `{"meta":{"rc":"error","msg":"api.err.MacUsed"}}`, "api.err.MacUsed", "[redacted].err.MacUsed"},
	} {
		err := decodeAPIError([]byte(tc.answer), payloadSecrets([]byte(tc.request)))
		if !err.HasCode("api.err.Other", tc.code) || err.HasCode("api.err.Other") || err.Message != tc.message {
			t.Errorf("%s, answered %s: message %q, has the code: %t", tc.request, tc.answer, err.Message, err.HasCode(tc.code))
		}
	}
	if err := (&APIError{Code: "api.err.X"}); !err.HasCode("api.err.X") || err.HasCode("") || new(APIError).HasCode("") {
		t.Error("an error made by hand must have the code in Code, and no empty code")
	}
}

// Callers can compare an APIError and use it as the key of a map.
var _ = map[APIError]bool{}

func TestSecretsChangeNoDecisionAndShowInNoForm(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	codes := []string{
		codeLoginRequired, codeNoHotspotZone, codeNoServer, codeCannotAdopt, codeCannotAdoptUnknown, codeUnknownDevice,
		"api.err.MacUsed", "api.err.4821", "error", "PORT_NOT_POE_CAPABLE",
	}
	pointer := regexp.MustCompile(`0x[0-9a-f]+`)
	names := fmt.Sprintf("%#v", APIError{}) + "error"
	untimed := &slog.HandlerOptions{ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}}
	for n := range 5000 {
		code := codes[rnd.IntN(len(codes))]
		var secrets []string
		for range 1 + rnd.IntN(4) {
			from := codes[rnd.IntN(len(codes))]
			start := rnd.IntN(len(from))
			secrets = append(secrets, from[start:start+1+rnd.IntN(len(from)-start)], fmt.Sprint(1000+rnd.IntN(9000)))
		}
		message := "unable to use " + strings.Join(secrets, " ") + " today"
		body := []string{
			`{"meta":{"rc":"error","msg":"` + code + `"}}`, `{"code":"` + code + `","message":"` + message + `"}`,
			`{"meta":{"rc":"error","msg":"api.err.Other"},"data":[{"rc":"error","msg":"` + code + `","validationError":{"field":"` + message + `"}}]}`,
		}[rnd.IntN(3)]
		plain, err := decodeAPIError([]byte(body), nil), decodeAPIError([]byte(body), secrets)
		for _, e := range []*APIError{plain, err} {
			e.Method, e.Status = http.MethodPost, []int{200, 400, 401, 404, 500}[n%5]
		}
		for _, c := range codes {
			if err.HasCode(c) != plain.HasCode(c) || err.HasCode(c) != (c == code) {
				t.Fatalf("answered %s, secrets %q: HasCode(%s) = %t", body, secrets, c, err.HasCode(c))
			}
		}
		if errors.Is(err, ErrLoginRequired) != errors.Is(plain, ErrLoginRequired) || refusedUnprocessed(err) != refusedUnprocessed(plain) ||
			mayHaveWritten(err) != mayHaveWritten(plain) || adoptNotReady(err) != adoptNotReady(plain) {
			t.Fatalf("answered %s: secrets %q changed a decision", body, secrets)
		}
		asJSON, _ := json.Marshal(err)
		var logged bytes.Buffer
		slog.New(slog.NewJSONHandler(&logged, untimed)).Info("", "a", err, "b", *err)
		slog.New(slog.NewTextHandler(&logged, untimed)).Info("", "a", err, "b", *err)
		shown := fmt.Sprintf("%v %+v %#v %+v %#v %+v %s %s", err, err, err, *err, *err, err.Validation, asJSON, &logged)
		shown = pointer.ReplaceAllString(shown, "")
		for _, secret := range secrets {
			if (len(secret) > 4 || fourDigits.MatchString(secret)) && !strings.Contains(names, secret) && strings.Contains(shown, secret) {
				t.Fatalf("answered %s: %q in %s", body, secret, shown)
			}
		}
	}
}
