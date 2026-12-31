package unifi

import (
	"bytes"
	"encoding/json"
	"net/url"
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

// redactText blots the secrets, and all that looksPrivate, out of text. They are
// looked for in the text as it came, so that none hides a part of another.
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
	wordRe     = regexp.MustCompile(`[^\s"]+`)
)

// looksPrivate reports whether a word can be an address with a user, a query or a
// fragment. An ordinary word can end in ? or start with # or @.
func looksPrivate(word string) bool {
	const marks = "@?#"
	return strings.ContainsAny(word, marks) && (strings.ContainsAny(word, "/=") ||
		strings.IndexAny(word, marks) < len(word)-1 && (strings.LastIndexAny(word, marks) > 0 || word[0] == '?'))
}

func hiddenBytes(text string, secrets []string) []bool {
	hidden := make([]bool, len(text))
	hide := func(start, end int) {
		for i := start; i < end; i++ {
			hidden[i] = true
		}
	}
	for _, m := range wordRe.FindAllStringIndex(text, -1) {
		if looksPrivate(text[m[0]:m[1]]) {
			hide(m[0], m[1])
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

const codePrefix = "api.err."

var codeRe = regexp.MustCompile(`^api\.err\.\w+$`)

// redactCode is redactText for a text that can be a code of the controller. Callers
// match many codes, so a short secret, or one in the prefix, leaves a code as it is.
func redactCode(text string, secrets []string) string {
	if slices.Contains(decisive, text) {
		return text
	}
	if !codeRe.MatchString(text) {
		return redactText(text, secrets)
	}
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		if utf8.RuneCountInString(secret) >= 5 && strings.Contains(text, secret) && !strings.Contains(codePrefix, secret) {
			return codePrefix + redactedText
		}
	}
	return text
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
				hide := secret || isSecretKey(k) || k == "url" && t["cmd"] == cmdUpgradeExternal
				if s, ok := val.(string); ok && hide && strings.HasSuffix(strings.ToLower(k), "url") {
					out = append(out, pieces(s)...) // the path of a webhook is a credential
				}
				walk(val, hide)
			}
		case []any:
			for _, item := range t {
				walk(item, secret)
			}
		case string:
			if slices.ContainsFunc(wordRe.FindAllString(t, -1), looksPrivate) {
				out = append(out, pieces(t)...)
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

// pieces splits text with an address at all that can separate its parts, as the
// controller may repeat one alone. Each is returned as it is and decoded, and what
// was encoded once or twice is split again.
func pieces(text string) []string {
	var out []string
	for round := range 3 {
		var decoded []string
		for part := range strings.FieldsFuncSeq(text, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(":/@?#&=", r) }) {
			out = append(out, part)
			for _, decode := range []func(string) (string, error){url.PathUnescape, url.QueryUnescape} {
				if plain, err := decode(part); round < 2 && err == nil && plain != part {
					decoded = append(decoded, plain)
				}
			}
		}
		out = append(out, decoded...)
		text = strings.Join(decoded, " ")
	}
	return out
}
