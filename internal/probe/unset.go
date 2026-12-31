package probe

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"oddparts.dev/go-unifi/internal/behavior"
)

// Instance is one freshly stored object to take an attribute off.
type Instance struct {
	// Stored is the object as a read returned it.
	Stored map[string]any
	// Put writes the object and answers the status and any refusal code.
	Put   func(map[string]any) (int, string, error)
	Read  func() (map[string]any, error)
	Close func()
}

// ErrNotStored says a create was accepted and dropped the attribute.
var ErrNotStored = errors.New("the create did not store")

// Refusal is an answer that rejected a write.
type Refusal struct {
	Status int
	Code   string
}

func (r *Refusal) Error() string { return fmt.Sprintf("refused with HTTP %d %s", r.Status, r.Code) }

// Refused reports an answer that judged the write itself. Login, permission,
// throttling and server failures say nothing about the value sent.
func Refused(status int, code string) bool {
	switch status {
	case 400, 422:
		return true
	case 401, 403, 408, 429:
		return false
	}
	return status/100 == 4 && strings.HasPrefix(code, "api.err.")
}

// crashesWithout are the fields whose absence was measured to crash the create,
// which then answers HTTP 500 and stores nothing: the name of a v1 object on 11,
// Nat's three, the DNS record's and the route's.
var crashesWithout = []string{"name", "protocol", "source_filter", "destination_filter", "record_type", "static-route_type"}

// Judged fails unless the answer to a write without field, or with it empty, was
// about the write. Any other would be recorded as the controller's rule.
func Judged(field string, status int, code string) error {
	if status/100 == 2 || Refused(status, code) || status == 500 && slices.Contains(crashesWithout, field) {
		return nil
	}
	return fmt.Errorf("the write for %s answered HTTP %d %s, which measures nothing", field, status, code)
}

// SameObject fails unless got is the object that stored was. In any other answer
// a field would read as cleared.
func SameObject(stored, got map[string]any) error {
	if got == nil {
		return errors.New("the read answered with no object, which measures nothing")
	}
	for _, key := range []string{"_id", "id"} {
		if want, ok := stored[key]; ok && want != got[key] {
			return fmt.Errorf("the read answered with another object than %v, which measures nothing", want)
		}
	}
	return nil
}

// NotServed fails unless the answer to a known-good create of asked says that the
// release does not serve the type. The channel plan's is measured to be HTTP 500,
// and one that stores nothing repeats what it was sent, without an id.
func NotServed(resource string, status int, code string, asked, answered map[string]any) error {
	id, _ := answered["_id"].(string)
	repeats, other := false, false
	for key, want := range asked {
		got, ok := answered[key]
		repeats = repeats || ok
		other = other || ok && id == "" && !JSONEqual(got, want)
	}
	repeats = repeats && !other
	if status/100 == 2 && repeats || Refused(status, code) || status == 500 && resource == "ChannelPlan" {
		return nil
	}
	return fmt.Errorf("the create of %s answered HTTP %d %s, which measures nothing", resource, status, code)
}

// DpiGroupSeed is a DPI group with app in it, or without one where the release
// stores no apps: an empty id would have the group refused for the app.
func DpiGroupSeed(name, app string) map[string]any {
	seed := map[string]any{"name": name, "enabled": true}
	if app != "" {
		seed["dpiapp_ids"] = []any{app}
	}
	return seed
}

// Unavailable reports an attribute the controller will not hold as it is set
// up, as opposed to a measurement that broke. It refuses such a write with 400.
func Unavailable(err error) bool {
	var refusal *Refusal
	return errors.Is(err, ErrNotStored) || errors.As(err, &refusal) && refusal.Status == 400
}

// MeasureUnset writes a zero, null and nothing at path, each to its own
// instance, and reads it back. def is the value stored when never sent.
func MeasureUnset(path string, def any, hasDef bool, open func() (Instance, error)) (behavior.EmptySemantics, error) {
	var out behavior.EmptySemantics
	for _, w := range []struct {
		kind string
		into *string
	}{{"EMPTY", &out.Empty}, {"NULL", &out.Null}, {"OMIT", &out.Omit}} {
		v, err := measureOne(w.kind, path, def, hasDef, open, &out.Wrote)
		if err != nil {
			return behavior.EmptySemantics{}, fmt.Errorf("%s: %w", w.kind, err)
		}
		*w.into = v
	}
	return out, nil
}

// measureOne sets wrote to the zero that an EMPTY measurement writes.
func measureOne(kind, path string, def any, hasDef bool, open func() (Instance, error), wrote *string) (string, error) {
	in, err := open()
	if err != nil {
		return "", err
	}
	defer in.Close()

	original, ok := ValueAt(in.Stored, path)
	if !ok || IsBlank(original) {
		return "", fmt.Errorf("%w %s (read back %v)", ErrNotStored, path, original)
	}
	if hasDef && JSONEqual(original, def) {
		return "", fmt.Errorf("%s was stored as the controller's default, %s", path, replacement(path, def))
	}
	// The stored object has to be writable as it is, or a refusal below says
	// nothing about the attribute.
	if status, code, err := in.Put(in.Stored); err != nil || status/100 != 2 {
		return "", fmt.Errorf("writing the object back unchanged answered HTTP %d %s (%s)", status, code, fmt.Sprint(err))
	}

	var doc map[string]any
	switch kind {
	case "OMIT":
		doc = WithoutPath(in.Stored, path)
	case "NULL":
		doc = WithPath(in.Stored, path, nil)
	default:
		zero, ok := zeroOf(original)
		if !ok {
			return "", fmt.Errorf("%s holds a %T, which has no zero value", path, original)
		}
		doc = WithPath(in.Stored, path, zero)
		raw, err := json.Marshal(zero)
		if err != nil {
			return "", err
		}
		*wrote = string(raw)
	}
	status, code, err := in.Put(doc)
	if err != nil {
		return "", err
	}
	if status/100 != 2 {
		if !Refused(status, code) {
			return "", fmt.Errorf("the write answered HTTP %d %s, which measures nothing", status, code)
		}
		return fmt.Sprintf("%s-REJECTED (%d %s)", kind, status, code), nil
	}
	after, err := in.Read()
	if err != nil {
		return "", err
	}
	if err := SameObject(in.Stored, after); err != nil {
		return "", err
	}
	got, present := ValueAt(after, path)
	switch {
	case !present || got == nil:
		return kind + "-CLEARS", nil
	case JSONEqual(got, original):
		if kind == "EMPTY" {
			return "EMPTY-IGNORED", nil
		}
		return kind + "-KEEPS", nil
	case IsBlank(got):
		raw, err := json.Marshal(got)
		return fmt.Sprintf("%s-CLEARS (stored %s)", kind, raw), err
	case hasDef && JSONEqual(got, def):
		return kind + "-REPLACED-default", nil
	}
	return kind + "-REPLACED-" + replacement(path, got), nil
}

var objectIDRe = regexp.MustCompile(`^"[0-9a-f]{24}"$`)

var secretRe = regexp.MustCompile(`(^|\.)x_|passw|passphrase|secret|token|psk|sim_pin|key|^community$|^device_auth$|configuration(_file)?$|^frr_bgpd_config$`)

// HoldsSecret reports a value that must stay out of a log and an artifact: its
// path, or a key inside it, names a credential or a file that carries one.
func HoldsSecret(path string, v any) bool {
	if secretRe.MatchString(path) {
		return true
	}
	switch t := v.(type) {
	case map[string]any:
		for k, inner := range t {
			if HoldsSecret(k, inner) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(t, func(inner any) bool { return HoldsSecret("", inner) })
	}
	return false
}

// replacement spells a stored value for the artifact, which must hold neither
// a secret nor an id that differs on every run.
func replacement(path string, v any) string {
	if HoldsSecret(path, v) {
		return "secret"
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	if objectIDRe.Match(raw) {
		return "id"
	}
	return string(raw)
}

// IsBlank reports an absent value or the empty form of its type.
func IsBlank(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return t == ""
	case bool:
		return !t
	case float64:
		return t == 0
	case []any:
		return len(t) == 0
	}
	return false
}

func zeroOf(v any) (any, bool) {
	switch v.(type) {
	case string:
		return "", true
	case bool:
		return false, true
	case float64:
		return 0, true
	case []any:
		return []any{}, true
	}
	return nil, false
}

// ValueAt reads a wire key, or "list.key" from the list's first element.
func ValueAt(doc map[string]any, path string) (any, bool) {
	head, rest, nested := strings.Cut(path, ".")
	v, ok := doc[head]
	if !nested || !ok {
		return v, ok
	}
	if list, isList := v.([]any); isList {
		if len(list) == 0 {
			return nil, false
		}
		v = list[0]
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, false
	}
	return ValueAt(m, rest)
}

// WithPath returns a copy of doc with path set, in every element of a list.
func WithPath(doc map[string]any, path string, value any) map[string]any {
	return editPath(doc, path, func(m map[string]any, key string) { m[key] = value })
}

// WithoutPath is WithPath removing the key.
func WithoutPath(doc map[string]any, path string) map[string]any {
	return editPath(doc, path, func(m map[string]any, key string) { delete(m, key) })
}

func editPath(doc map[string]any, path string, edit func(map[string]any, string)) map[string]any {
	out := maps.Clone(doc)
	head, rest, nested := strings.Cut(path, ".")
	if !nested {
		edit(out, head)
		return out
	}
	switch v := out[head].(type) {
	case map[string]any:
		out[head] = editPath(v, rest, edit)
	case []any:
		list := slices.Clone(v)
		for i, e := range list {
			if m, ok := e.(map[string]any); ok {
				list[i] = editPath(m, rest, edit)
			}
		}
		out[head] = list
	}
	return out
}

// verdictWord is an unset verdict without its parenthesis.
func verdictWord(v string) string {
	word, _, _ := strings.Cut(v, " (")
	return word
}

var branchVerdictRe = regexp.MustCompile(`(?:\(|; )([\w-]+): (?:EMPTY|NULL|OMIT)-`)

// verdictWords is a verdict's word, or for one that varies each branch's.
func verdictWords(v string) string {
	word := verdictWord(v)
	if !strings.HasSuffix(word, "-VARIES") {
		return word
	}
	starts := branchVerdictRe.FindAllStringSubmatchIndex(v, -1)
	for i, at := range starts {
		end := len(v)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		word += " " + strings.TrimSuffix(verdictWord(v[at[2]:end]), ")")
	}
	return word
}

// SameUnset reports a measurement agreeing with the recorded one on every branch,
// refusal codes and stored zero forms aside. An older record lacks the write.
func SameUnset(recorded, got behavior.EmptySemantics) bool {
	a, b := recorded, got
	return (a.Wrote == "" || a.Wrote == b.Wrote) && verdictWords(a.Empty) == verdictWords(b.Empty) && verdictWords(a.Null) == verdictWords(b.Null) &&
		verdictWords(a.Omit) == verdictWords(b.Omit)
}

// MergeUnset folds one attribute's measurements on several kinds of object
// into one: a write they disagree about reads "<KIND>-VARIES (...)".
func MergeUnset(byBranch map[string]behavior.EmptySemantics) behavior.EmptySemantics {
	branches := slices.Sorted(maps.Keys(byBranch))
	merge := func(kind string, get func(behavior.EmptySemantics) string) string {
		first := get(byBranch[branches[0]])
		var all []string
		agreed := true
		for _, b := range branches {
			v := get(byBranch[b])
			agreed = agreed && verdictWord(v) == verdictWord(first)
			all = append(all, b+": "+v)
		}
		if agreed {
			return first
		}
		return kind + "-VARIES (" + strings.Join(all, "; ") + ")"
	}
	wrote := byBranch[branches[0]].Wrote
	var writes []string
	for _, b := range branches {
		writes = append(writes, b+": "+byBranch[b].Wrote)
	}
	if slices.ContainsFunc(branches, func(b string) bool { return byBranch[b].Wrote != wrote }) {
		wrote = "VARIES (" + strings.Join(writes, "; ") + ")"
	}
	return behavior.EmptySemantics{
		Wrote: wrote,
		Empty: merge("EMPTY", func(s behavior.EmptySemantics) string { return s.Empty }),
		Omit:  merge("OMIT", func(s behavior.EmptySemantics) string { return s.Omit }),
		Null:  merge("NULL", func(s behavior.EmptySemantics) string { return s.Null }),
	}
}
