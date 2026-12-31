package unifi

import (
	"bytes"
	"cmp"
	"encoding/json"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const redactedText = "[redacted]"

// redactBody returns a request or an answer for an error, without the secrets,
// the credentials in URLs, and the values under sensitive names.
func redactBody(b []byte, secrets []string) string {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber() // to keep numbers as they were written
	var v any
	if !json.Valid(b) || d.Decode(&v) != nil {
		return redactText(string(bytes.TrimSpace(b)), secrets)
	}
	out, err := json.Marshal(redactValue(v, false, secrets))
	if err != nil {
		return "[body omitted]"
	}
	return string(out)
}

func redactValue(v any, sensitive bool, secrets []string) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[redactText(k, secrets)] = redactValue(val, sensitive || isSensitiveKey(k), secrets)
		}
		return out
	case []any:
		for i := range t {
			t[i] = redactValue(t[i], sensitive, secrets)
		}
	case string:
		if sensitive {
			return "REDACTED"
		}
		return redactText(t, secrets)
	case json.Number:
		if sensitive {
			return "REDACTED"
		}
		if text := redactText(t.String(), secrets); text != t.String() {
			return text
		}
	}
	return v
}

// redactText blots the secrets, and the credentials of any URL, out of text. All
// are looked for in the text as it came, so that none hides a part of another.
func redactText(text string, secrets []string) string {
	hidden := hiddenBytes(text, secrets)
	var out strings.Builder
	for i := range len(text) {
		switch {
		case !hidden[i]:
			out.WriteByte(text[i])
		case i == 0 || !hidden[i-1]:
			out.WriteString(redactedText)
		}
	}
	return out.String()
}

var fourDigits = regexp.MustCompile(`^\d{4}$`)

func hiddenBytes(text string, secrets []string) []bool {
	hidden := make([]bool, len(text))
	secrets = slices.Clone(secrets)
	for word := range strings.FieldsSeq(text) {
		secrets = append(secrets, urlSecrets(word)...)
	}
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		// A short one can be part of ordinary words, unless it is a PIN.
		short := len(secret) < 5 && !fourDigits.MatchString(secret)
		for start := 0; secret != ""; start++ {
			i := strings.Index(text[start:], secret)
			if i < 0 {
				break
			}
			start += i
			end := start + len(secret)
			if short && (endsInWord(text[:start]) || startsInWord(text[end:])) {
				continue
			}
			for j := start; j < end; j++ {
				hidden[j] = true
			}
		}
	}
	// Text can quote JSON, which spells a secret in another way.
	if plain, from := unescape(text); plain != text {
		for i, hide := range hiddenBytes(plain, secrets) {
			for j := from[i]; hide && j < from[i+1]; j++ {
				hidden[j] = true
			}
		}
	}
	return hidden
}

func inWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func endsInWord(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return inWord(r)
}

func startsInWord(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return inWord(r)
}

var escapeRe = regexp.MustCompile(`\\(["\\/bfnrt]|u[dD][89abAB][0-9a-fA-F]{2}\\u[dD][c-fC-F][0-9a-fA-F]{2}|u[0-9a-fA-F]{4})`)

// unescape decodes the JSON escapes in text. Byte i of the result was written
// from from[i] to from[i+1].
func unescape(text string) (plain string, from []int) {
	var out []byte
	add := func(s string, at, width int) {
		for i := range len(s) {
			from = append(from, at+i*width)
		}
		out = append(out, s...)
	}
	done := 0
	for _, m := range escapeRe.FindAllStringIndex(text, -1) {
		var decoded string
		_ = json.Unmarshal([]byte(`"`+text[m[0]:m[1]]+`"`), &decoded)
		add(text[done:m[0]], done, 1)
		add(decoded, m[0], 0)
		done = m[1]
	}
	add(text[done:], done, 1)
	return string(out), append(from, len(text))
}

func isSensitiveKey(k string) bool {
	return sensitiveWireFields[strings.ToLower(k)] || isSecretKey(k)
}

// isSecretKey is isSensitiveKey without the plain names on the controller's list,
// such as name and hostname: blotting out their values would garble an error.
func isSecretKey(k string) bool {
	lk := strings.ToLower(k)
	return sensitiveNamePattern.MatchString(lk) || strings.Contains(lk, "pre_shared_key") ||
		sensitiveWireFields[lk] && strings.HasPrefix(lk, "x_")
}

// payloadSecrets returns the values a request body holds under secret names and
// in URLs, as the controller may repeat one in an error.
func payloadSecrets(b []byte) []string {
	var out []string
	var walk func(v any, secret bool)
	walk = func(v any, secret bool) {
		switch t := v.(type) {
		case map[string]any:
			for k, val := range t {
				// The URL of an external upgrade can be signed. Other objects have a plain url.
				walk(val, secret || isSecretKey(k) || k == "url" && t["cmd"] == cmdUpgradeExternal)
			}
		case []any:
			for _, item := range t {
				walk(item, secret)
			}
		case string:
			for _, s := range append(strings.Fields(t), t) { // a URL can have a space in it
				out = append(out, urlSecrets(s)...)
			}
			if !secret {
				return
			}
			out = append(out, t)
			// A refusal of a configuration may quote one line of it.
			for line := range strings.Lines(t) {
				if line = strings.TrimSpace(line); len(line) >= 5 {
					out = append(out, line)
				}
			}
			// One of a secret URL may leave out its query or its host.
			address := t
			if i := strings.IndexAny(t, "?#"); i >= 0 {
				address = t[:i]
			}
			if _, rest, ok := strings.Cut(address, "://"); ok {
				if i := strings.Index(rest, "/"); i >= 0 && len(rest) > i+1 {
					out = append(out, address, rest[i:], path.Base(rest))
				}
			}
		case json.Number:
			if secret {
				out = append(out, t.String())
			}
		}
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if d.Decode(&v) == nil {
		walk(v, false)
	}
	return out
}

// userinfoRe finds what precedes a host, even if it has characters that a URL
// should escape. A digit after the colon can be a port.
var userinfoRe = regexp.MustCompile(`//([^/?#]*|[^\s/?#@:]+:\D[^\s@]*)@`)

// urlSecrets returns the parts of a URL that can be a credential of their own.
// The controller accepts URLs that url.Parse does not.
func urlSecrets(s string) []string {
	var out []string
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		query := s[i+1:]
		if strings.Contains(s[:i], "//") && !strings.Contains(query, "=") {
			query = "token=" + query // a credential can stand there without a name
		}
		out = querySecrets(query)
	}
	for _, m := range userinfoRe.FindAllStringSubmatch(s, -1) {
		user, password, _ := strings.Cut(m[1], ":")
		secret := cmp.Or(password, user) // a lone user name is often a token
		plain, _ := url.PathUnescape(secret)
		out = append(out, secret, plain)
	}
	return out
}

var credentialParam = regexp.MustCompile(`(?i)pass|pwd|secret|token|ticket|key|auth|cred|sig|session|code|(^|_)pin$`)

// querySecrets returns the values of a query, raw and decoded. A short one under
// a plain name is more likely a filter such as true than a credential.
func querySecrets(query string) []string {
	var out []string
	for pair := range strings.FieldsFuncSeq(query, func(r rune) bool { return r == '&' || r == '#' }) {
		name, raw, _ := strings.Cut(pair, "=")
		if name == "" {
			continue // a regular expression has ?=
		}
		if plain, err := url.QueryUnescape(name); err == nil {
			name = plain
		}
		value, _ := url.QueryUnescape(raw) // empty when it is escaped badly
		for _, v := range []string{raw, value} {
			if len(v) >= 5 || fourDigits.MatchString(v) || credentialParam.MatchString(name) {
				out = append(out, v)
			}
		}
	}
	return out
}
