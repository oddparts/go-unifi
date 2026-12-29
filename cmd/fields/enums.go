package main

import (
	"fmt"
	"strconv"
	"strings"

	"oddparts.dev/go-unifi/internal/fields"
)

// bounds is a resolved numeric range for one validation pattern. Resolving
// one scans a large domain, and patterns repeat across fields, so callers
// cache by pattern.
type bounds struct {
	low, high int64
	ok        bool
}

// validationEntry is one generated field's schema validation metadata,
// captured while the resource is generated so meta can publish it.
type validationEntry struct {
	TypeName  string // the Go type the field belongs to
	JSONName  string
	Pattern   string
	FieldType string
}

// collectValidation walks every type a resource generates and returns the
// fields carrying a validation pattern.
func collectValidation(r *ResourceInfo) []validationEntry {
	var out []validationEntry
	for typeName, typ := range r.Types {
		if typ == nil {
			continue
		}
		for _, f := range typ.Fields {
			if f == nil || f.FieldValidation == "" || f.JSONName == "" {
				continue
			}
			out = append(out, validationEntry{
				TypeName:  typeName,
				JSONName:  f.JSONName,
				Pattern:   f.FieldValidation,
				FieldType: f.FieldType,
			})
		}
	}
	return out
}

// constraint is one field's rule, laid out as meta.Constraint.
type constraint struct {
	Pattern              string
	Values               []string
	Int64Values          []int64
	Min, Max             int64
	HasBounds            bool
	MinLength, MaxLength int64
	HasLength            bool
}

// constraintFor resolves e's rule, caching numeric bounds in rangeCache.
func constraintFor(e validationEntry, rangeCache map[string]bounds) constraint {
	c := constraint{Pattern: e.Pattern}
	switch e.FieldType {
	case fields.Int:
		if c.Int64Values = enumInt64Values(e.Pattern); c.Int64Values != nil {
			break
		}
		b, cached := rangeCache[e.Pattern]
		if !cached {
			b.low, b.high, b.ok = numericRange(e.Pattern)
			rangeCache[e.Pattern] = b
		}
		if b.ok {
			c.Min, c.Max, c.HasBounds = b.low, b.high, true
		}
	default:
		if c.Values = enumValues(e.Pattern); c.Values != nil {
			break
		}
		if low, high, ok := lengthBounds(e.Pattern); ok {
			c.MinLength, c.MaxLength, c.HasLength = low, high, true
		}
	}
	return c
}

// constraintBody renders e's rule as the fields of a constraint literal.
func constraintBody(e validationEntry, rangeCache map[string]bounds) string {
	c := constraintFor(e, rangeCache)
	body := fmt.Sprintf("Pattern: %q", c.Pattern)
	switch {
	case c.Int64Values != nil:
		body += fmt.Sprintf(", Int64Values: []int64{%s}", int64List(c.Int64Values))
	case c.HasBounds:
		body += fmt.Sprintf(", Min: %d, Max: %d, HasBounds: true", c.Min, c.Max)
	case c.Values != nil:
		body += fmt.Sprintf(", Values: []string{%s}", quotedList(c.Values))
	case c.HasLength:
		body += fmt.Sprintf(", MinLength: %d, MaxLength: %d, HasLength: true", c.MinLength, c.MaxLength)
	}
	return body
}

// quotedList renders vs as Go source: `"a", "b"`.
func quotedList(vs []string) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = strconv.Quote(v)
	}
	return strings.Join(parts, ", ")
}

// int64List renders vs as Go source: `1, 2, 3`.
func int64List(vs []int64) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, ", ")
}

// enumValues extracts the alternatives from a schema validation pattern that
// is a plain enumeration, and returns nil for everything else.
//
// The controller ships one regex per field, and only some of those regexes
// are enumerations wearing a disguise. Consumers want the enumerations: the
// Terraform provider hand-transcribes ~91 of them into OneOf validators
// today, and a transcription that drifts from the schema is invisible until
// a user hits it (openvpn_encryption_cipher was transcribed as AES_256_GCM
// against a schema that has only ever said AES_256_CBC|BF_CBC).
//
// So the bar here is not "extract as many as possible". A wrong list is worse
// than no list: it makes a consumer reject values the controller accepts, and
// that failure reads as a controller bug rather than a generator bug. Every
// alternative must be a bare literal; anything carrying regex syntax, and any
// pattern that also permits the empty string, yields nil.
//
// Accepted:
//
//	AES_256_CBC|BF_CBC   bare alternation
//	^(a|b|c)$            one anchored wrapping group
//	^a$|^b$|^c$          per-alternative anchors
//
// Rejected, with real examples:
//
//	^any$|^(([0-9]…)\.){3}…$   ipsec_local_ip -- a literal mixed with a pattern
//	^0$|^-?([1-9]…)$           dhcpd_time_offset -- a numeric range, not a set
//	[^\"\' ]+                  x_ipsec_pre_shared_key -- not an alternation
//	.{1,128}                   priority -- a length bound
//	^auto$|^manual$|^$         permits "", which a bare OneOf would reject
func enumValues(pattern string) []string {
	p := strings.TrimSpace(pattern)
	if p == "" {
		return nil
	}

	// Unwrap exactly one anchored group -- ^(a|b)$ -- provided it holds no
	// nested groups. Anything deeper is a pattern, not an enumeration.
	if strings.HasPrefix(p, "^(") && strings.HasSuffix(p, ")$") {
		if inner := p[2 : len(p)-2]; !strings.ContainsAny(inner, "()") {
			p = inner
		}
	}

	if !strings.Contains(p, "|") {
		return nil
	}

	parts := strings.Split(p, "|")
	values := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	for _, part := range parts {
		v := strings.TrimSpace(part)
		v = strings.TrimPrefix(v, "^")
		v = strings.TrimSuffix(v, "$")

		// An empty alternative means the field also accepts "". Callers
		// build membership checks from this list, and one that omits ""
		// would reject a value the controller takes, so refuse the lot.
		if v == "" || !isLiteral(v) {
			return nil
		}
		if seen[v] {
			continue
		}
		seen[v] = true
		values = append(values, v)
	}

	// A single alternative is a fixed value, not a choice.
	if len(values) < 2 {
		return nil
	}
	return values
}

// enumInt64Values is enumValues projected onto integers, for fields the
// generator typed as int64. It yields nothing unless every alternative parses,
// so a string enumeration can never reach an int64 consumer.
func enumInt64Values(pattern string) []int64 {
	values := enumValues(pattern)
	if len(values) == 0 {
		return nil
	}

	out := make([]int64, 0, len(values))
	for _, v := range values {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}

// isLiteral reports whether s is free of regex syntax, i.e. whether it stands
// for exactly itself. Hyphens and underscores are literals outside a
// character class, and real enum values use both (aes-128-cmac, tcp_udp).
func isLiteral(s string) bool {
	for _, r := range s {
		switch r {
		case '^', '$', '|', '(', ')', '[', ']', '{', '}', '.', '*', '+', '?', '\\':
			return false
		}
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}
