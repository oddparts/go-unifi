package unifi

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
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

// redactText blots the secrets, and the user and query of any URL, out of text.
// All are looked for in the text as it came, so that none hides a part of another.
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

var (
	fourDigits = regexp.MustCompile(`^\d{4}$`)
	// It does not guess what is a credential, so an @ in a path hides the host too.
	urlPrivateRe = regexp.MustCompile(`//\S*@|[?#][^\s"]*`)
)

func hiddenBytes(text string, secrets []string) []bool {
	hidden := make([]bool, len(text))
	hide := func(start, end int) {
		for i := start; i < end; i++ {
			hidden[i] = true
		}
	}
	if start := strings.Index(text, "//"); start >= 0 {
		for _, m := range urlPrivateRe.FindAllStringIndex(text[start:], -1) {
			hide(start+m[0], start+m[1])
		}
	}
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		// A short one can be part of ordinary words, unless it is a PIN.
		short := utf8.RuneCountInString(secret) < 5 && !fourDigits.MatchString(secret)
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
			hide(start, end)
		}
	}
	// Text can quote JSON, which spells a secret in another way.
	if plain, from := unescape(text); plain != text {
		for i, h := range hiddenBytes(plain, secrets) {
			if h {
				hide(from[i], from[i+1])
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
			out = append(out, urlSecrets(t)...)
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
			if _, rest, ok := strings.Cut(t, "//"); ok {
				if i := strings.IndexAny(rest, "?#"); i >= 0 {
					rest = rest[:i]
				}
				if i := strings.Index(rest, "/"); i >= 0 && rest[i:] != "/" {
					out = append(out, spellings(append(strings.Split(rest[i:], "/"), rest[i:])...)...)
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

// urlSecrets returns the user info and the query of a URL, whole and in the parts
// that an answer can repeat. The URL need not be valid, or have no space in it.
func urlSecrets(s string) []string {
	if !strings.Contains(s, "/") {
		return nil
	}
	var parts []string
	for _, u := range append(strings.Fields(s), s) {
		if _, rest, ok := strings.Cut(u, "//"); ok {
			if i := strings.LastIndex(rest, "@"); i >= 0 {
				user, password, _ := strings.Cut(rest[:i], ":")
				parts = append(parts, rest[:i], user, password)
			}
		}
		i := strings.IndexAny(u, "?#")
		if i < 0 {
			continue
		}
		query := u[i+1:]
		parts = append(parts, query)
		for part := range strings.FieldsFuncSeq(query, func(r rune) bool { return r == '&' || r == '#' }) {
			name, value, _ := strings.Cut(part, "=")
			if strings.Trim(value, "=") == "" {
				value = name // Base64 can end in =
			}
			parts = append(parts, part, value)
		}
	}
	return spellings(parts...)
}

// spellings returns the parts of a URL as they are and decoded.
func spellings(parts ...string) []string {
	out := parts
	for _, part := range parts {
		path, _ := url.PathUnescape(part) // empty when it is escaped badly
		query, _ := url.QueryUnescape(part)
		out = append(out, path, query)
	}
	return out
}
