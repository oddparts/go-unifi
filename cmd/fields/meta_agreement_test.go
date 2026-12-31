package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/fields"
	"oddparts.dev/go-unifi/meta"
	"oddparts.dev/go-unifi/unifi"
)

// The meta package is checked here against what it was generated from: the Go
// types, the measurements under schemas/, and the definitions extracted from
// each release. The captured release's definitions exist only after go
// generate, so without them their facts are checked one way.

type metaNode struct {
	id       string // package.GoType.wire.path
	resource *meta.ResourceMeta
	field    *meta.FieldMeta
}

// metaTree is meta indexed by the names the artifacts use.
type metaTree struct {
	t      *testing.T
	nodes  []metaNode
	byID   map[string]*meta.FieldMeta
	byType map[string][]string // type name -> ids of the objects of that type
}

func newMetaTree(t *testing.T) *metaTree {
	tr := &metaTree{t: t, byID: map[string]*meta.FieldMeta{}, byType: map[string][]string{}}
	var walk func(r *meta.ResourceMeta, id string, fields []meta.FieldMeta)
	walk = func(r *meta.ResourceMeta, id string, fields []meta.FieldMeta) {
		for i := range fields {
			f := &fields[i]
			child := id + "." + f.Wire
			if _, dup := tr.byID[child]; dup {
				t.Fatalf("meta lists %s twice", child)
			}
			tr.byID[child] = f
			tr.nodes = append(tr.nodes, metaNode{child, r, f})
			if f.Struct != "" {
				tr.byType[f.Struct] = append(tr.byType[f.Struct], child)
			}
			walk(r, child, f.Fields)
		}
	}
	for i := range meta.Resources {
		r := &meta.Resources[i]
		walk(r, r.Package+"."+r.GoType, r.Fields)
	}
	for _, r := range meta.Resources {
		tr.byType[r.Name] = []string{r.Package + "." + r.GoType}
	}
	return tr
}

// ids resolves an artifact's type name and dotted path.
func (tr *metaTree) ids(key, path string) []string {
	at := tr.byType[key]
	if len(at) == 0 {
		tr.t.Errorf("meta has no type %q", key)
	}
	out := make([]string, len(at))
	for i, id := range at {
		out[i] = id
		if path != "" {
			out[i] += "." + strings.ReplaceAll(path, "[]", "")
		}
	}
	return out
}

type metaFactSet map[string]bool

func (f metaFactSet) add(ids []string, release, family string, value any) {
	for _, id := range ids {
		f[fmt.Sprintf("%s %s %s %v", release, family, id, value)] = true
	}
}

// same reports every difference. meta may hold more than want in the families
// named in oneWay.
func same(t *testing.T, got, want metaFactSet, oneWay ...string) {
	t.Helper()
	var diff []string
	for line := range got {
		if family := strings.Fields(line)[1]; !want[line] && !slices.Contains(oneWay, family) {
			diff = append(diff, "only in meta:   "+line)
		}
	}
	for line := range want {
		if !got[line] {
			diff = append(diff, "missing in meta: "+line)
		}
	}
	slices.Sort(diff)
	if len(diff) > 0 {
		t.Errorf("%d differences, first:\n%s", len(diff), strings.Join(diff[:min(len(diff), 30)], "\n"))
	}
	if len(want) == 0 {
		t.Error("compared nothing")
	}
}

func sorted(s []string) []string { return slices.Sorted(slices.Values(s)) }

// goStruct is one wire struct as the source declares it.
type goStruct struct {
	embeds []string
	fields map[string]goField // by wire name
	root   bool               // declares a generated resource, not a nested type
}

type goField struct{ goName, goType, doc, rule string }

// goStructs parses the tagged structs of the two wire packages, keyed
// package.Type. Patch and create bodies are not wire objects of their own.
func goStructs(t *testing.T) map[string]goStruct {
	t.Helper()
	out := map[string]goStruct{}
	for _, pkg := range []string{"unifi", "unifi/settings"} {
		files, err := filepath.Glob(filepath.Join("../..", pkg, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			first := true
			var names []string
			ast.Inspect(file, func(n ast.Node) bool {
				spec, ok := n.(*ast.TypeSpec)
				if !ok {
					return true
				}
				st, ok := spec.Type.(*ast.StructType)
				if !ok || !spec.Name.IsExported() || strings.HasSuffix(spec.Name.Name, "Patch") || strings.HasSuffix(spec.Name.Name, "Create") {
					return true
				}
				s := goStruct{fields: map[string]goField{}}
				for _, f := range st.Fields.List {
					if len(f.Names) == 0 {
						s.embeds = append(s.embeds, types.ExprString(f.Type))
						continue
					}
					if f.Tag == nil {
						continue
					}
					tag, _ := strconv.Unquote(f.Tag.Value)
					wire, _, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")
					if wire == "" || wire == "-" {
						continue
					}
					g := goField{goName: f.Names[0].Name, goType: types.ExprString(f.Type), doc: f.Doc.Text()}
					if f.Comment != nil && strings.HasSuffix(name, ".generated.go") {
						g.rule = strings.TrimSpace(strings.TrimPrefix(f.Comment.List[0].Text, "//"))
					}
					s.fields[wire] = g
				}
				if len(s.fields) > 0 || slices.Contains(s.embeds, "BaseSetting") {
					out[pkg+"."+spec.Name.Name] = s
					names = append(names, spec.Name.Name)
				}
				first = false
				return true
			})
			if first || !strings.HasSuffix(name, ".generated.go") || len(names) == 0 {
				continue
			}
			// The generator names a nested type after its parent and field.
			key := pkg + "." + slices.MinFunc(names, func(a, b string) int { return len(a) - len(b) })
			s := out[key]
			s.root = true
			out[key] = s
		}
	}
	if len(out) < 200 {
		t.Fatalf("read %d wire structs", len(out))
	}
	return out
}

// wireShape is meta's name for a Go type.
func wireShape(goType string) string {
	goType = strings.TrimPrefix(goType, "*")
	if elem, ok := strings.CutPrefix(goType, "[]"); ok {
		return "array<" + wireShape(elem) + ">"
	}
	if elem, ok := strings.CutPrefix(goType, "map[string]"); ok {
		return "map<" + wireShape(elem) + ">"
	}
	switch goType {
	case "bool", "types.Bool":
		return "bool"
	case "string", "types.Number":
		return "string"
	case "int", "int64", "DeviceState", "types.NumberOrFalse":
		return "int64"
	case "float64":
		return "number"
	}
	return "object"
}

// TestMetaMatchesTheGoTypes covers every wire type's fields, both ways, and
// the validation rule and release span the source states beside each.
func TestMetaMatchesTheGoTypes(t *testing.T) {
	structs := goStructs(t)
	embedded := map[string]bool{}
	for key, s := range structs {
		for _, e := range s.embeds {
			embedded[key[:strings.LastIndex(key, ".")+1]+e] = true
		}
	}
	got, want := metaFactSet{}, metaFactSet{}
	for key, s := range structs {
		if embedded[key] {
			continue
		}
		dot := strings.LastIndex(key, ".")
		modelled, ok := meta.Lookup(key[:dot], key[dot+1:])
		if !ok {
			t.Errorf("meta has no %s", key)
			continue
		}
		for _, f := range modelled {
			if f.GoName == "" || f.Embedded != "" {
				continue
			}
			id := []string{key + "." + f.Wire}
			got.add(id, "", "field", fmt.Sprintf("%s %s pointer=%t envelope=%t", f.GoName, f.Type, f.Pointer, f.Envelope))
			if f.Constraint != nil {
				got.add(id, "", "rule", f.Constraint.Pattern)
			}
			if s.root && f.Since+f.Until != "" {
				got.add(id, "", "span", lifecycleDoc(lifecycle{Since: f.Since, Until: f.Until}))
			}
		}
		for wire, f := range s.fields {
			id := []string{key + "." + wire}
			// ClientInfo reports a site_id but is not a stored object.
			envelope := s.root && key != "unifi.ClientInfo" && strings.HasPrefix(key, "unifi.") && slices.Contains(envelopeJSONKeys, wire)
			want.add(id, "", "field", fmt.Sprintf("%s %s pointer=%t envelope=%t", f.goName, wireShape(f.goType), strings.HasPrefix(f.goType, "*"), envelope))
			if f.rule != "" {
				want.add(id, "", "rule", f.rule)
			}
			if doc := strings.TrimSpace(f.doc); lifecycleDocRe.MatchString(doc) {
				want.add(id, "", "span", doc)
			}
		}
	}
	same(t, got, want)

	// Nothing in meta names a type the source does not have.
	var walk func(pkg string, fs []meta.FieldMeta)
	walk = func(pkg string, fs []meta.FieldMeta) {
		for _, f := range fs {
			if f.Struct != "" && len(structs[pkg+"."+f.Struct].fields) == 0 {
				t.Errorf("meta nests %s.%s, which the source does not declare", pkg, f.Struct)
			}
			walk(pkg, f.Fields)
		}
	}
	for _, r := range meta.Resources {
		if s, ok := structs[r.Package+"."+r.GoType]; !ok || (len(s.fields) == 0 && len(s.embeds) == 0) {
			t.Errorf("meta lists %s.%s, which the source does not declare", r.Package, r.GoType)
		}
		walk(r.Package, r.Fields)
	}
}

var lifecycleDocRe = regexp.MustCompile(`^(Only on|Removed in) UniFi Network`)

var literalListRe = regexp.MustCompile(`^[\w-]+(\|[\w-]+)+$`)

// TestConstraintsFollowTheirPatterns runs each decoded rule against the
// pattern it was decoded from.
func TestConstraintsFollowTheirPatterns(t *testing.T) {
	decoded := 0
	for _, n := range newMetaTree(t).nodes {
		c := n.field.Constraint
		if c == nil {
			continue
		}
		re, err := compileAnchored(c.Pattern)
		if err != nil {
			continue // lookaround, which RE2 has not
		}
		accepts := func(v string, want bool) {
			decoded++
			if re.MatchString(v) != want {
				t.Errorf("%s: %q accepts %q = %t, want %t", n.id, c.Pattern, v, !want, want)
			}
		}
		// A pattern that only lists literals names every value.
		if literalListRe.MatchString(c.Pattern) {
			for named := range strings.SplitSeq(c.Pattern, "|") {
				number, err := strconv.ParseInt(named, 10, 64)
				if !slices.Contains(c.Values, named) && (err != nil || !slices.Contains(c.Int64Values, number)) {
					t.Errorf("%s: %q does not list %q", n.id, c.Pattern, named)
				}
			}
		}
		for _, v := range c.Values {
			accepts(v, true)
		}
		for _, v := range c.Int64Values {
			accepts(strconv.FormatInt(v, 10), true)
		}
		if c.HasBounds {
			for v, want := range map[int64]bool{c.Min - 1: false, c.Min: true, c.Max: true, c.Max + 1: false} {
				accepts(strconv.FormatInt(v, 10), want)
			}
		}
	}
	if decoded < 500 {
		t.Errorf("checked %d values", decoded)
	}
}

func TestMetaGivesNoPathOfAHandWrittenClient(t *testing.T) {
	want := map[string]string{"ClientInfo": "", "DeviceTag": "", "WireGuardPeer": "", "WLAN": "wlanconf", "ACLRule": "v2 acl-rules"}
	for _, r := range meta.Resources {
		path, ok := want[r.GoType]
		if !ok || r.Package != "unifi" {
			continue
		}
		got := r.Path
		if r.V2 {
			got = "v2 " + got
		}
		if got != path {
			t.Errorf("%s: path %q, want %q", r.GoType, got, path)
		}
		delete(want, r.GoType)
	}
	if len(want) != 0 {
		t.Errorf("meta lacks %v", want)
	}
}

func TestMetaSensitiveMatchesTheClient(t *testing.T) {
	got, want := metaFactSet{}, metaFactSet{}
	for _, n := range newMetaTree(t).nodes {
		if n.field.Sensitive {
			got.add([]string{n.id}, "", "sensitive", true)
		}
		wire := n.id[strings.LastIndex(n.id, ".")+1:]
		if n.field.GoName != "" && slices.Contains(unifi.SensitiveFieldsByCollection[n.resource.Collection], wire) {
			want.add([]string{n.id}, "", "sensitive", true)
		}
	}
	same(t, got, want)
}

// TestMetaSpansMatchTheDefinitions compares the two releases' definitions,
// nested fields included.
func TestMetaSpansMatchTheDefinitions(t *testing.T) {
	needDefinitions(t)
	tr := newMetaTree(t)
	got, want := metaFactSet{}, metaFactSet{}
	for _, n := range tr.nodes {
		if n.field.Since+n.field.Until != "" {
			got.add([]string{n.id}, "", "span", n.field.Since+"/"+n.field.Until)
		}
	}
	for _, r := range meta.Resources {
		if r.Since+r.Until != "" {
			got.add([]string{r.Package + "." + r.GoType}, "", "span", r.Since+"/"+r.Until)
		}
	}
	lives, err := mergeFieldDirs(floorDefinitions, currentDefinitions, t.TempDir(), unifi.FloorVersion, unifi.UnifiVersion)
	if err != nil {
		t.Fatal(err)
	}
	for file, byPath := range lives {
		name := cleanName(strings.TrimSuffix(file, ".json"), fileReps)
		if resourceOverrides()[name].Skip {
			continue
		}
		for path, l := range byPath {
			want.add(tr.ids(name, path), "", "span", l.Since+"/"+l.Until)
		}
	}
	same(t, got, want)
}

const (
	floorDefinitions   = "../../schemas/floor/fields"
	currentDefinitions = "../../schemas/fields"
)

func captureExtracted() bool {
	_, err := os.Stat(filepath.Join(currentDefinitions, v2FactsDir))
	return err == nil
}

// needDefinitions skips a test that reads the extracted definitions in a tree
// without them. UNIFI_TEST_REQUIRE makes that a failure.
func needDefinitions(t *testing.T) {
	t.Helper()
	if captureExtracted() {
		return
	}
	const missing = "no extracted definitions: run .github/scripts/fetch-locked-artifacts.sh <store> and " +
		"GO_UNIFI_CONTENT_STORE=<store> go generate ./..."
	if os.Getenv("UNIFI_TEST_REQUIRE") != "" {
		t.Fatal(missing)
	}
	t.Skip(missing)
}

// TestMetaMatchesTheMeasurements compares every per-release fact meta carries
// with the artifact or class definition it came from.
func TestMetaMatchesTheMeasurements(t *testing.T) {
	tr := newMetaTree(t)
	got, want := metaFactSet{}, metaFactSet{}

	branchNames := func(r *meta.ResourceMeta, set meta.BranchSet) []string {
		var out []string
		for i, b := range r.Branches {
			if set&(1<<i) != 0 {
				out = append(out, b)
			}
		}
		return sorted(out)
	}
	names := func(set meta.Releases) []string {
		var out []string
		for _, name := range meta.ReleaseNames {
			if set.Has(name) {
				out = append(out, name)
			}
		}
		return out
	}
	for i := range meta.Resources {
		r := &meta.Resources[i]
		id := []string{r.Package + "." + r.GoType}
		for _, m := range r.Measured {
			for _, rel := range names(m.Releases) {
				if m.NotServed != "" {
					got.add(id, rel, "not_served", m.NotServed)
				}
				for _, b := range branchNames(r, m.Branches) {
					got.add(id, rel, "branches", b)
				}
				for _, req := range m.CreateRequiredWhen {
					got.add(id, rel, "create_when "+req.When, sorted(req.Fields))
				}
				for _, req := range m.UpdateRequiredWhen {
					got.add(id, rel, "update_when "+req.When, sorted(req.Fields))
				}
				for _, c := range m.Combinations {
					got.add(id, rel, "combination "+c.When, c.Accepted)
				}
				for _, b := range branchNames(r, m.Populated) {
					got.add(id, rel, "measured_populates", b)
				}
			}
		}
	}
	for _, n := range tr.nodes {
		id := []string{n.id}
		for _, m := range n.field.Measured {
			for _, rel := range names(m.Releases) {
				add := func(ok bool, family string, value any) {
					if ok {
						got.add(id, rel, family, value)
					}
				}
				add(m.RequiredOnCreate, "required", true)
				add(m.MinItems != 0, "min_items", m.MinItems)
				add(m.Range != nil, "range", m.Range)
				if e := m.Enum; e != nil {
					accepted := map[string]string{}
					for _, p := range e.Accepted {
						accepted[p[0]] = p[1]
					}
					add(true, "enum", fmt.Sprint(accepted, e.Refused))
					for _, v := range e.Unmeasured {
						add(true, "enum_unmeasured", v)
					}
				}
				add(m.ValueTried, "value_tried", true)
				add(m.ReadOnly, "read_only", true)
				add(m.Discarded, "discarded", true)
				add(m.AbsentWhenUnset, "absent", true)
				add(m.NeverAssigned, "never_assigned", true)
				add(m.HasFactoryDefault, "factory_default", m.FactoryDefault)
				add(m.Written != "", "written", m.Written)
				add(m.DeclaredOn != 0, "declared", branchNames(n.resource, m.DeclaredOn))
				add(m.Swept, "applies", branchNames(n.resource, m.StoredOn))
				add(m.RefusedEverywhere, "refused_everywhere", true)
				for _, b := range branchNames(n.resource, m.PopulatedOn) {
					add(true, "populates", b)
				}
				add(len(m.UISends) > 0, "ui_sends", m.UISends)
				add(m.Owns != nil, "owns", fmt.Sprint(sorted(m.Owns), sorted(m.UOSExcludes)))
				add(m.Mirrors != "", "mirrors", m.Mirrors)
				add(m.SideEffects != "", "side_effects", m.SideEffects)
				add(m.Empty != "", "empty", m.Empty+" "+m.Omit+" "+m.Null)
				for _, c := range m.EmptyWhen {
					add(true, "empty_when "+c.When, c.Empty+" "+c.Omit)
				}
			}
		}
	}

	typeID := func(key string) []string { return tr.ids(key, "") }
	each := func(rel, family string, byType map[string][]string) {
		for key, paths := range byType {
			for _, p := range paths {
				want.add(tr.ids(key, p), rel, family, true)
			}
		}
	}
	releases, err := loadReleaseBehaviors("../..", unifi.FloorVersion, unifi.UnifiVersion)
	if err != nil {
		t.Fatal(err)
	}
	if err := loadDeclaredFacts(releases, func(release string) string {
		if release == unifi.FloorVersion {
			return floorDefinitions
		}
		return currentDefinitions
	}); err != nil {
		t.Fatal(err)
	}
	when := func(key, rel, family string, byBranch map[string][]string) {
		for b, f := range byBranch {
			want.add(typeID(key), rel, family+" "+b, sorted(f))
		}
	}
	applies := func(key, rel, family string, branches []string, byPath map[string][]string) {
		for _, b := range branches {
			want.add(typeID(key), rel, "branches", b)
		}
		for p, v := range byPath {
			want.add(tr.ids(key, p), rel, family, sorted(v))
		}
	}
	for _, r := range releases {
		rel := r.Release
		each(rel, "read_only", r.DeclaredReadOnly)
		for key, d := range r.Declared {
			applies(key, rel, "declared", d.Branches, d.AppliesWhen)
		}
		for key, byPath := range r.UISendsWhen {
			for p, conditions := range byPath {
				var sends []string
				for _, c := range conditions {
					var pairs []string
					for _, k := range slices.Sorted(maps.Keys(c)) {
						pairs = append(pairs, k+"="+c[k])
					}
					sends = append(sends, strings.Join(pairs, ","))
				}
				want.add(tr.ids(key, p), rel, "ui_sends", sends)
			}
		}
		for key, w := range r.Measured.Writes {
			paths := func(family string, list []string) { each(rel, family, map[string][]string{key: list}) }
			paths("required", w.RequiredOnCreate)
			paths("read_only", w.ReadOnly)
			paths("absent", w.AbsentWhenUnset)
			paths("never_assigned", w.NeverAssigned)
			if w.NotServed != "" {
				want.add(typeID(key), rel, "not_served", w.NotServed)
			}
			applies(key, rel, "applies", w.Branches, w.AppliesWhen)
			when(key, rel, "create_when", w.RequiredOnCreateWhen)
			when(key, rel, "update_when", w.RequiredOnUpdateWhen)
			for p, v := range w.Ranges {
				want.add(tr.ids(key, p), rel, "range", &meta.Range{Min: v.Min, Max: v.Max})
			}
			for p, v := range w.Enums {
				accepted := v.Accepted
				if accepted == nil {
					accepted = map[string]string{}
				}
				want.add(tr.ids(key, p), rel, "enum", fmt.Sprint(accepted, sorted(v.Refused)))
				for _, u := range v.Unmeasured {
					want.add(tr.ids(key, p), rel, "enum_unmeasured", u)
				}
			}
			for p := range w.ValueVerdicts {
				want.add(tr.ids(key, p), rel, "value_tried", true)
			}
			for p, v := range w.FactoryDefaults {
				want.add(tr.ids(key, p), rel, "factory_default", v)
			}
			for p, v := range w.StoredWhenWritten {
				verdict, _, _ := strings.Cut(v, " (")
				want.add(tr.ids(key, p), rel, "written", verdict)
			}
			for b, list := range w.ControllerPopulates {
				want.add(typeID(key), rel, "measured_populates", b)
				for _, p := range list {
					want.add(tr.ids(key, p), rel, "populates", b)
				}
			}
			for p, v := range w.Mirrors {
				want.add(tr.ids(key, p), rel, "mirrors", v)
			}
			for p, v := range w.SideEffects {
				want.add(tr.ids(key, p), rel, "side_effects", v)
			}
		}
	}

	owned, err := fields.LoadReleasePreferences()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range owned {
		for key, byMode := range r.Tables {
			for mode, p := range byMode {
				want.add(tr.ids(key, mode), r.Release, "owns", fmt.Sprint(sorted(p.Owns), sorted(p.UOSExcludes)))
			}
		}
	}

	for _, r := range releases {
		a := r.Measured
		each(r.Release, "discarded", a.Discarded)
		for key, byWhen := range a.Capabilities {
			for when, c := range byWhen {
				want.add(tr.ids(key, ""), r.Release, "combination "+when, c.Accepted)
			}
		}
		for key, w := range a.Writes {
			// Every branch that tried the field refused it, and the sweep
			// recorded no applicability for it.
			refused := map[string]bool{}
			for _, outcomes := range w.FieldOutcomes {
				for p, v := range outcomes {
					if strings.Contains(p, " ") {
						continue
					}
					all, seen := refused[p]
					refused[p] = (all || !seen) && strings.HasPrefix(v, "refused")
				}
			}
			for p, all := range refused {
				if _, applied := w.AppliesWhen[p]; all && !applied {
					want.add(tr.ids(key, p), r.Release, "refused_everywhere", true)
				}
			}
			for p, v := range w.MinItems {
				want.add(tr.ids(key, p), r.Release, "min_items", v)
			}
		}
		// The empty family is keyed by type, collection or update-path segment.
		typeOf := func(key string) string {
			if _, ok := tr.byType[key]; ok {
				return key
			}
			for _, res := range meta.Resources {
				if res.Collection == key || res.Path == key {
					return res.Name
				}
			}
			for _, name := range slices.Sorted(maps.Keys(a.Writes)) {
				segments := strings.Split(strings.TrimSuffix(a.Writes[name].UpdatePath, "/{id}"), "/")
				if segments[len(segments)-1] == key {
					return name
				}
			}
			return key
		}
		empty := map[string]behavior.EmptySemantics{}
		for _, section := range []map[string]map[string]behavior.EmptySemantics{a.Empty, a.Unset} {
			for key, byPath := range section {
				for p, v := range byPath {
					empty[typeOf(key)+" "+p] = v
				}
			}
		}
		word := func(s string) string { w, _, _ := strings.Cut(s, " ("); return w }
		for key, v := range empty {
			typ, p, _ := strings.Cut(key, " ")
			want.add(tr.ids(typ, p), r.Release, "empty", word(v.Empty)+" "+word(v.Omit)+" "+word(v.Null))
		}
		for key, byPath := range a.EmptyWhen {
			for p, cases := range byPath {
				for when, v := range cases {
					want.add(tr.ids(typeOf(key), p), r.Release, "empty_when "+when, v.Empty+" "+v.Omit)
				}
			}
		}

		// The sections meta does not publish still name types it has.
		for section, keys := range map[string][]string{
			"coercions":        slices.Collect(maps.Keys(a.Coercions)),
			"rejected_creates": slices.Collect(maps.Keys(a.RejectedCreates)),
			"replays":          slices.Collect(maps.Keys(a.Replays)),
			"uos_writes":       slices.Collect(maps.Keys(a.UOSWrites)),
		} {
			for _, key := range keys {
				if len(tr.byType[typeOf(key)]) == 0 {
					t.Errorf("%s section %s names %q, which no wire type has", r.Artifact, section, key)
				}
			}
		}
	}
	if captureExtracted() {
		same(t, got, want)
	} else {
		same(t, got, want, "branches", "declared", "read_only", "ui_sends", "enum_unmeasured")
	}
}
