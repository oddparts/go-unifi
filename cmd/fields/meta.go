package main

import (
	"bytes"
	"cmp"
	"fmt"
	"go/format"
	"go/types"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/fields"
)

// metaInput is what a generation run knows that the generated types do not
// say. Structure comes from the finished tree, hand-written types included.
type metaInput struct {
	resources  map[string]*ResourceInfo // generated resources by StructName
	index      map[string]resourceIndexEntry
	validation map[string][]validationEntry // by package
	lifecycles map[string]map[string]lifecycle
	sensitive  sensitiveIndex
	releases   []releaseBehavior
}

type metaResource struct {
	pkg, goType, name, collection, path string
	v2                                  bool
	ownClient                           bool // written by hand, on paths of its own
	since, until                        string
	branches                            []string
	measured                            []metaResourceFacts // per release
	fields                              []*metaField
}

type metaResourceFacts struct {
	notServed              string
	branches, populated    uint64
	createWhen, updateWhen map[string][]string
	combinations           map[string]behavior.Capability
}

type metaField struct {
	wire, goName, typ, strct, embedded string
	pointer, envelope, sensitive       bool
	since, until                       string
	createDefault, alwaysArray         bool
	clearable                          bool
	constraint                         string
	facts                              []metaFacts // per release
	fields                             []*metaField
}

// metaFacts mirrors meta.Measured for one release.
type metaFacts struct {
	required, valueTried, readOnly, discarded, absent, never bool
	swept, refusedAll                                        bool
	minItems                                                 int
	rng                                                      *behavior.IntRange
	enum                                                     *behavior.EnumVocabulary
	factory                                                  *string
	written, mirrors, sideEffects, empty, omit, null         string
	wrote                                                    string // the JSON that empty is about
	declaredOn, storedOn, populatedOn                        uint64
	uiSends, owns, uosExcludes                               []string
	emptyWhen                                                map[string]behavior.EmptySemantics
}

// generateMeta renders meta/meta.generated.go from the tree under root.
func generateMeta(root string, in metaInput) ([]byte, error) {
	resources, err := metaStructure(root, in)
	if err != nil {
		return nil, err
	}
	b := &metaBuilder{resources: resources, releases: len(in.releases)}
	b.addStatic(in)
	if err := b.addLifecycles(in.lifecycles); err != nil {
		return nil, err
	}
	for i, r := range in.releases {
		if err := b.addRelease(i, r); err != nil {
			return nil, fmt.Errorf("meta: release %s: %w", r.Release, err)
		}
	}
	platforms, err := b.addOwnership()
	if err != nil {
		return nil, err
	}
	return b.render(in.releases, platforms)
}

// metaStructure reads the wire structs of unifi and unifi/settings, patch and
// create bodies aside. Those no other type nests become resources.
func metaStructure(root string, in metaInput) ([]*metaResource, error) {
	pkgs, err := packages.Load(&packages.Config{Dir: root, Mode: packages.NeedName | packages.NeedTypes},
		"./unifi", "./unifi/settings")
	if err != nil {
		return nil, err
	}
	creates := map[string]bool{}
	flags := map[string]*FieldInfo{} // package.Type.wire
	for name, r := range in.resources {
		if n := r.Network(); n != nil {
			for _, t := range n.Types {
				creates[t.Name+"Create"] = true
			}
		}
		pkg := "unifi"
		if r.IsSetting() {
			pkg = "unifi/settings"
		}
		for typeName, t := range r.Types {
			if typeName == name && r.IsSetting() {
				typeName = r.CleanStructName()
			}
			for _, f := range t.Fields {
				if f != nil {
					flags[pkg+"."+typeName+"."+f.JSONName] = f
				}
			}
		}
	}

	var out []*metaResource
	for _, p := range pkgs {
		if len(p.Errors) > 0 {
			return nil, fmt.Errorf("meta: load %s: %w", p.PkgPath, p.Errors[0])
		}
		pkg := "unifi"
		if p.Name == "settings" {
			pkg = "unifi/settings"
		}
		w := metaWalker{pkg: pkg, flags: flags, nested: map[*types.TypeName]bool{}}
		roots := map[*types.TypeName][]*metaField{}
		for _, name := range p.Types.Scope().Names() {
			obj, ok := p.Types.Scope().Lookup(name).(*types.TypeName)
			if !ok || !obj.Exported() || creates[name] || strings.HasSuffix(name, "Patch") {
				continue
			}
			s, ok := obj.Type().Underlying().(*types.Struct)
			if !ok {
				continue
			}
			if fields := w.walk(s, obj, map[*types.TypeName]bool{obj: true}); len(fields) > 0 {
				roots[obj] = fields
			}
		}
		for obj, fields := range roots {
			if w.nested[obj] {
				continue
			}
			r := &metaResource{pkg: pkg, goType: obj.Name(), name: obj.Name(), fields: fields}
			if pkg == "unifi/settings" {
				r.name, r.collection = "Setting"+obj.Name(), "setting"
			}
			if g := in.resources[r.name]; g != nil {
				r.path, r.v2, r.ownClient = g.ResourcePath, g.IsV2(), !g.IsSetting() && !g.emitsAny()
				if entry, ok := in.index[r.name]; ok {
					r.collection = entry.Collection
					for _, f := range r.fields {
						f.envelope = slices.Contains(entry.Envelope, f.wire)
					}
				}
			} else if r.collection == "" {
				if r.collection, err = restCollection(p.Fset.Position(obj.Pos()).Filename); err != nil {
					return nil, err
				}
			}
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].pkg+"."+out[i].goType < out[j].pkg+"."+out[j].goType
	})
	return out, nil
}

// restCollection is the one rest collection a hand-written type's file
// addresses, empty when it addresses none or several.
func restCollection(filename string) (string, error) {
	src, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	found := map[string]bool{}
	for _, m := range restPathRe.FindAllSubmatch(src, -1) {
		found[string(m[1])] = true
	}
	if len(found) != 1 {
		return "", nil
	}
	return slices.Collect(maps.Keys(found))[0], nil
}

var restPathRe = regexp.MustCompile(`api/s/%s/rest/([a-z0-9_]+)`)

type metaWalker struct {
	pkg    string
	flags  map[string]*FieldInfo
	nested map[*types.TypeName]bool
}

// walk returns s's tagged fields sorted by wire name, embedded ones promoted.
func (w metaWalker) walk(s *types.Struct, owner *types.TypeName, seen map[*types.TypeName]bool) []*metaField {
	var out []*metaField
	for i := range s.NumFields() {
		member := s.Field(i)
		wire, _, _ := strings.Cut(reflect.StructTag(s.Tag(i)).Get("json"), ",")
		shape, nested, obj := metaShape(member.Type())
		if wire == "" || wire == "-" {
			if member.Embedded() && wire == "" && nested != nil {
				w.nested[obj] = true
				for _, f := range w.walk(nested, obj, seen) {
					f.embedded = cmp.Or(f.embedded, obj.Name())
					out = append(out, f)
				}
			}
			continue
		}
		if !member.Exported() {
			continue
		}
		_, pointer := member.Type().(*types.Pointer)
		f := &metaField{wire: wire, goName: member.Name(), typ: shape, pointer: pointer}
		if info := w.flags[w.pkg+"."+owner.Name()+"."+wire]; info != nil {
			f.createDefault = info.CreateDefault
			f.alwaysArray = info.NilAsEmpty || info.AlwaysArray
			f.clearable = info.Clearable
		}
		if nested != nil && !seen[obj] {
			w.nested[obj] = true
			seen[obj] = true
			f.strct, f.fields = obj.Name(), w.walk(nested, obj, seen)
			delete(seen, obj)
		}
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].wire < out[j].wire })
	return out
}

// metaShape names a field's wire shape, and the struct it holds if any.
func metaShape(t types.Type) (string, *types.Struct, *types.TypeName) {
	switch t := t.(type) {
	case *types.Slice:
		inner, s, obj := metaShape(t.Elem())
		return "array<" + inner + ">", s, obj
	case *types.Map:
		inner, s, obj := metaShape(t.Elem())
		return "map<" + inner + ">", s, obj
	case *types.Pointer:
		return metaShape(t.Elem())
	case *types.Alias:
		return metaShape(types.Unalias(t))
	case *types.Named:
		if s, ok := t.Underlying().(*types.Struct); ok {
			return "object", s, t.Obj()
		}
		return metaShape(t.Underlying())
	case *types.Basic:
		switch t.Kind() {
		case types.Bool:
			return "bool", nil, nil
		case types.String:
			return "string", nil, nil
		case types.Float32, types.Float64:
			return "number", nil, nil
		default:
			return "int64", nil, nil
		}
	}
	return "unknown", nil, nil
}

type metaBuilder struct {
	resources []*metaResource
	releases  int
}

// metaAt is one place a type's facts land: a resource, and the fields under
// it that the type is.
type metaAt struct {
	res    *metaResource
	fields *[]*metaField
}

// locate finds the type go-unifi's tables call key: a resource by name, or
// every object holding a nested type of that name.
func (b *metaBuilder) locate(key string) []metaAt {
	var out []metaAt
	for _, r := range b.resources {
		if r.name == key {
			return []metaAt{{r, &r.fields}}
		}
	}
	var walk func(r *metaResource, fields []*metaField)
	walk = func(r *metaResource, fields []*metaField) {
		for _, f := range fields {
			if f.strct == key {
				out = append(out, metaAt{r, &f.fields})
			}
			walk(r, f.fields)
		}
	}
	for _, r := range b.resources {
		walk(r, r.fields)
	}
	return out
}

// field resolves a dotted wire path, "[]" marking an array of objects. A
// wire the types do not model is added without a GoName, so no fact is lost.
func (at metaAt) field(path string) *metaField {
	fields := at.fields
	var f *metaField
	for _, wire := range strings.Split(path, ".") {
		wire = strings.TrimSuffix(wire, "[]")
		i, found := slices.BinarySearchFunc(*fields, wire, func(f *metaField, w string) int {
			return strings.Compare(f.wire, w)
		})
		if !found {
			*fields = slices.Insert(*fields, i, &metaField{wire: wire})
		}
		f = (*fields)[i]
		fields = &f.fields
	}
	return f
}

// facts calls set on release i's facts for key's field at path.
func (b *metaBuilder) facts(i int, key, path string, set func(*metaFacts)) error {
	at := b.locate(key)
	if len(at) == 0 {
		return fmt.Errorf("facts name type %q, which no wire type has", key)
	}
	for _, a := range at {
		f := a.field(path)
		if f.facts == nil {
			f.facts = make([]metaFacts, b.releases)
		}
		set(&f.facts[i])
	}
	return nil
}

// emptyArrayCreates is the list that a hand-written create sends as [] when it
// is nil. meta's create test compares it with the requests.
var emptyArrayCreates = map[string]string{"PowerSupervisor": "power_sources", "WireGuardPeer": "allowed_ips"}

func (b *metaBuilder) addStatic(in metaInput) {
	rules := map[string]string{} // package.Type.wire
	ranges := map[string]bounds{}
	for pkg, entries := range in.validation {
		for _, e := range entries {
			if _, done := ranges[e.Pattern]; !done && e.FieldType == fields.Int {
				var r bounds
				r.low, r.high, r.ok = numericRange(e.Pattern)
				ranges[e.Pattern] = r
			}
			rules[pkg+"."+e.TypeName+"."+e.JSONName] = constraintBody(e, ranges)
		}
	}
	for _, r := range b.resources {
		secret := map[string]bool{}
		for name := range in.sensitive[r.collection] {
			secret[name] = isSecretName(name)
		}
		var walk func(goType, parent string, fields []*metaField)
		walk = func(goType, parent string, fields []*metaField) {
			for _, f := range fields {
				f.sensitive = secret[f.wire] || secret[parent+"."+f.wire]
				f.constraint = rules[r.pkg+"."+goType+"."+f.wire]
				walk(f.strct, f.wire, f.fields)
			}
		}
		// A settings section's rules are filed under its full name.
		walk(r.name, "", r.fields)
		if wire := emptyArrayCreates[r.goType]; wire != "" {
			metaAt{r, &r.fields}.field(wire).alwaysArray = true
		}
		// What Create synthesizes and no struct field carries.
		if r.pkg == "unifi" {
			for _, wire := range slices.Sorted(maps.Keys(resourceOverrides()[r.goType].Synthetic)) {
				metaAt{r, &r.fields}.field(wire).createDefault = true
			}
		}
	}
}

func (b *metaBuilder) addLifecycles(table map[string]map[string]lifecycle) error {
	for key, byPath := range table {
		at := b.locate(key)
		if len(at) == 0 {
			return fmt.Errorf("meta: lifecycles name type %q, which no wire type has", key)
		}
		for path, l := range byPath {
			for _, a := range at {
				if path == "" {
					a.res.since, a.res.until = l.Since, l.Until
					continue
				}
				f := a.field(path)
				f.since, f.until = l.Since, l.Until
			}
		}
	}
	return nil
}

// emptyKey is the type the empty family's key measures: a type name, a
// collection, or the path segment a type's writes go to.
func (b *metaBuilder) emptyKey(key string, writes map[string]behavior.WriteContract) string {
	if len(b.locate(key)) > 0 {
		return key
	}
	for _, r := range b.resources {
		if r.collection == key || r.path == key {
			return r.name
		}
	}
	for _, name := range slices.Sorted(maps.Keys(writes)) {
		segments := strings.Split(strings.TrimSuffix(writes[name].UpdatePath, "/{id}"), "/")
		if segments[len(segments)-1] == key {
			return name
		}
	}
	return key
}

func (b *metaBuilder) addRelease(i int, r releaseBehavior) error {
	m := r.Measured
	var errs []error
	set := func(key, path string, fn func(*metaFacts)) {
		if err := b.facts(i, key, path, fn); err != nil {
			errs = append(errs, err)
		}
	}
	branches, applies, err := releaseApplicability(r)
	if err != nil {
		return err
	}
	readOnly, err := releaseReadOnly(r)
	if err != nil {
		return err
	}

	// Branch bits are the union over releases, so they are collected first.
	resourceFacts := func(key string) (*metaResource, *metaResourceFacts) {
		at := b.locate(key)
		if len(at) != 1 || at[0].res.name != key {
			errs = append(errs, fmt.Errorf("type-wide facts name %q, which is not one resource", key))
			return &metaResource{}, &metaResourceFacts{}
		}
		res := at[0].res
		if res.measured == nil {
			res.measured = make([]metaResourceFacts, b.releases)
		}
		return res, &res.measured[i]
	}
	bit := func(res *metaResource, branch string) uint64 {
		n := slices.Index(res.branches, branch)
		if n < 0 {
			n = len(res.branches)
			res.branches = append(res.branches, branch)
			if n > 63 {
				errs = append(errs, fmt.Errorf("%s has more than 64 branches", res.name))
			}
		}
		return 1 << n
	}
	set2 := func(res *metaResource, names []string) (mask uint64) {
		for _, branch := range slices.Sorted(slices.Values(names)) {
			mask |= bit(res, branch)
		}
		return mask
	}
	for _, key := range slices.Sorted(maps.Keys(branches)) {
		res, f := resourceFacts(key)
		f.branches = set2(res, branches[key])
	}
	for _, key := range slices.Sorted(maps.Keys(applies)) {
		for _, path := range slices.Sorted(maps.Keys(applies[key])) {
			res, _ := resourceFacts(key)
			mask := set2(res, applies[key][path])
			_, declared := r.Declared[key]
			set(key, path, func(f *metaFacts) {
				if declared {
					f.declaredOn = mask
				} else {
					f.swept, f.storedOn = true, mask
				}
			})
		}
	}
	for key, paths := range readOnly {
		for _, path := range paths {
			set(key, path, func(f *metaFacts) { f.readOnly = true })
		}
	}
	for key, byPath := range r.UISendsWhen {
		for path, conditions := range byPath {
			var when []string
			for _, c := range conditions {
				var pairs []string
				for _, k := range slices.Sorted(maps.Keys(c)) {
					pairs = append(pairs, k+"="+c[k])
				}
				when = append(when, strings.Join(pairs, ","))
			}
			set(key, path, func(f *metaFacts) { f.uiSends = when })
		}
	}

	for _, key := range slices.Sorted(maps.Keys(m.Writes)) {
		w := m.Writes[key]
		if w.NotServed != "" {
			_, f := resourceFacts(key)
			f.notServed = w.NotServed
		}
		if len(w.RequiredOnCreateWhen) > 0 {
			_, f := resourceFacts(key)
			f.createWhen = w.RequiredOnCreateWhen
		}
		if w.RequiredOnUpdateWhen != nil {
			_, f := resourceFacts(key)
			f.updateWhen = w.RequiredOnUpdateWhen
		}
		for _, branch := range slices.Sorted(maps.Keys(w.ControllerPopulates)) {
			res, f := resourceFacts(key)
			mask := bit(res, branch)
			f.populated |= mask
			for _, path := range w.ControllerPopulates[branch] {
				set(key, path, func(f *metaFacts) { f.populatedOn |= mask })
			}
		}
		for _, path := range w.RequiredOnCreate {
			set(key, path, func(f *metaFacts) { f.required = true })
		}
		for path, n := range w.MinItems {
			set(key, path, func(f *metaFacts) { f.minItems = n })
		}
		for path, rng := range w.Ranges {
			set(key, path, func(f *metaFacts) { f.rng = &rng })
		}
		for path, enum := range w.Enums {
			set(key, path, func(f *metaFacts) { f.enum = &enum })
		}
		for path := range w.ValueVerdicts {
			set(key, path, func(f *metaFacts) { f.valueTried = true })
		}
		for _, path := range w.AbsentWhenUnset {
			set(key, path, func(f *metaFacts) { f.absent = true })
		}
		for _, path := range w.NeverAssigned {
			set(key, path, func(f *metaFacts) { f.never = true })
		}
		for path, v := range w.FactoryDefaults {
			set(key, path, func(f *metaFacts) { f.factory = &v })
		}
		for path, outcome := range w.StoredWhenWritten {
			verdict, _, _ := strings.Cut(outcome, " (")
			set(key, path, func(f *metaFacts) { f.written = verdict })
		}
		for path, v := range w.Mirrors {
			set(key, path, func(f *metaFacts) { f.mirrors = v })
		}
		for path, v := range w.SideEffects {
			set(key, path, func(f *metaFacts) { f.sideEffects = v })
		}
		refused := map[string]bool{}
		for _, outcomes := range w.FieldOutcomes {
			for path, outcome := range outcomes {
				if strings.Contains(path, " ") {
					continue
				}
				all, seen := refused[path]
				refused[path] = (all || !seen) && strings.HasPrefix(outcome, "refused")
			}
		}
		for path, all := range refused {
			if _, applied := w.AppliesWhen[path]; all && !applied {
				set(key, path, func(f *metaFacts) { f.refusedAll = true })
			}
		}
	}

	for _, key := range slices.Sorted(maps.Keys(m.Capabilities)) {
		_, f := resourceFacts(key)
		f.combinations = m.Capabilities[key]
	}
	for key, paths := range m.Discarded {
		for _, path := range paths {
			set(key, path, func(f *metaFacts) { f.discarded = true })
		}
	}
	for key, byPath := range m.Empty {
		for path, v := range byPath {
			set(b.emptyKey(key, m.Writes), path, func(f *metaFacts) {
				f.empty, f.omit, f.null, f.wrote = v.Empty, v.Omit, v.Null, v.Wrote
			})
		}
	}
	// Set after Empty: Unset wrote the zero value the SDK sends, where an
	// Empty entry for a number may have written "".
	for key, byPath := range m.Unset {
		for path, v := range byPath {
			word := func(s string) string { w, _, _ := strings.Cut(s, " ("); return w }
			set(b.emptyKey(key, m.Writes), path, func(f *metaFacts) {
				f.empty, f.omit, f.null, f.wrote = word(v.Empty), word(v.Omit), word(v.Null), word(v.Wrote)
			})
		}
	}
	for key, byPath := range m.EmptyWhen {
		for path, v := range byPath {
			set(b.emptyKey(key, m.Writes), path, func(f *metaFacts) { f.emptyWhen = v })
		}
	}
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}

// addOwnership adds each release's preference ownership, and returns the
// product each release's was measured on.
func (b *metaBuilder) addOwnership() ([]string, error) {
	releases, err := loadReleasePreferences()
	if err != nil {
		return nil, err
	}
	var platforms []string
	for i, r := range releases {
		if i >= b.releases {
			return nil, fmt.Errorf("meta: ownership covers more releases than behaviour")
		}
		platforms = append(platforms, r.MeasuredOn)
		for key, byMode := range r.Tables {
			for mode, pref := range byMode {
				err := b.facts(i, key, mode, func(f *metaFacts) {
					f.owns = append([]string{}, pref.Owns...)
					f.uosExcludes = pref.UOSExcludes
				})
				if err != nil {
					return nil, fmt.Errorf("meta: ownership: %w", err)
				}
			}
		}
	}
	return platforms, nil
}

func (b *metaBuilder) render(releases []releaseBehavior, platforms []string) ([]byte, error) {
	var names []string
	for _, r := range releases {
		names = append(names, r.Release)
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, `// Code generated by cmd/fields. DO NOT EDIT.

package meta

// ReleaseNames is the controller releases that were measured, oldest first.
var ReleaseNames = []string{%s}

// OwnershipMeasuredOn is, per release, the product Measured's Owns came
// from: "standalone" or "unifi-os".
var OwnershipMeasuredOn = []string{%s}

// Resources is every wire type no other type nests, by package and GoType.
var Resources = []ResourceMeta{
`, quotedList(names), quotedList(platforms))
	for _, r := range b.resources {
		fmt.Fprintf(&out, "{Package: %q, GoType: %q, Name: %q", r.pkg, r.goType, r.name)
		writeStrings(&out, "Collection", r.collection)
		if !r.ownClient {
			writeStrings(&out, "Path", r.path)
			if r.v2 {
				out.WriteString(", V2: true")
			}
		}
		writeStrings(&out, "Since", r.since, "Until", r.until)
		if len(r.branches) > 0 {
			fmt.Fprintf(&out, ",\nBranches: []string{%s}", quotedList(r.branches))
		}
		var bodies []string
		for _, f := range r.measured {
			bodies = append(bodies, f.body())
		}
		writeMeasured(&out, "ResourceMeasured", bodies)
		out.WriteString(",\nFields: ")
		writeMetaFields(&out, r.fields)
		out.WriteString("},\n")
	}
	out.WriteString("}\n")
	return format.Source(out.Bytes())
}

// writeStrings writes each non-empty name, value pair.
func writeStrings(out *bytes.Buffer, pairs ...string) {
	for i := 0; i < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			fmt.Fprintf(out, ", %s: %q", pairs[i], pairs[i+1])
		}
	}
}

// writeMeasured writes one entry per distinct body, naming the releases that
// share it. bodies is indexed by release.
func writeMeasured(out *bytes.Buffer, typ string, bodies []string) {
	var entries []string
	for i, body := range bodies {
		if body == "" || slices.Index(bodies, body) != i {
			continue
		}
		mask := 0
		for j, other := range bodies {
			if other == body {
				mask |= 1 << j
			}
		}
		entries = append(entries, fmt.Sprintf("{Releases: %d%s}", mask, body))
	}
	if len(entries) > 0 {
		fmt.Fprintf(out, ", Measured: []%s{%s}", typ, strings.Join(entries, ", "))
	}
}

func writeMetaFields(out *bytes.Buffer, fields []*metaField) {
	out.WriteString("[]FieldMeta{\n")
	for _, f := range fields {
		fmt.Fprintf(out, "{Wire: %q", f.wire)
		writeStrings(out, "GoName", f.goName, "Type", f.typ, "Struct", f.strct, "Embedded", f.embedded)
		for _, flag := range []struct {
			name string
			set  bool
		}{
			{"Pointer", f.pointer},
			{"Envelope", f.envelope},
			{"Sensitive", f.sensitive},
			{"CreateDefault", f.createDefault},
			{"AlwaysArrayOnCreate", f.alwaysArray},
			{"ClearableSlot", f.clearable},
		} {
			if flag.set {
				fmt.Fprintf(out, ", %s: true", flag.name)
			}
		}
		writeStrings(out, "Since", f.since, "Until", f.until)
		if c := f.clearStrategy(); c != "" {
			fmt.Fprintf(out, ", ClearStrategy: %s", c)
		}
		if f.constraint != "" {
			fmt.Fprintf(out, ", Constraint: &Constraint{%s}", f.constraint)
		}
		var bodies []string
		for _, facts := range f.facts {
			bodies = append(bodies, facts.body())
		}
		writeMeasured(out, "Measured", bodies)
		if len(f.fields) > 0 {
			out.WriteString(", Fields: ")
			writeMetaFields(out, f.fields)
		}
		out.WriteString("},\n")
	}
	out.WriteString("}")
}

func unsetVaries(verdict string) bool { return strings.HasSuffix(verdict, "-VARIES") }

// clearStrategy is what every release that measured the field agrees clears
// it. A clearable slot with no measurement here was measured to clear on "".
func (f *metaField) clearStrategy() string {
	strategy := ""
	for _, m := range f.facts {
		var s string
		switch {
		case m.empty == "":
			continue
		case m.empty == "EMPTY-CLEARS" && m.wrote == "VARIES":
			return "" // each kind of object may need its own write
		case m.empty == "EMPTY-CLEARS" && f.typ != "string" && m.wrote != `""`:
			s = "ClearWithZero"
		case m.empty == "EMPTY-CLEARS":
			s = "ClearWithEmpty"
		case m.omit == "OMIT-CLEARS":
			s = "ClearByOmitting"
		case m.null == "NULL-CLEARS":
			s = "ClearWithNull"
		case slices.ContainsFunc([]string{m.empty, m.omit, m.null}, unsetVaries):
			return "" // depends on the kind of object
		case m.omit == "" || m.null == "":
			return "" // a write nobody tried might clear it
		default:
			s = "ClearNotPossible"
		}
		if strategy != "" && strategy != s {
			return ""
		}
		strategy = s
	}
	if strategy == "" && f.clearable {
		return "ClearWithEmpty"
	}
	return strategy
}

func (f metaResourceFacts) body() string {
	var out bytes.Buffer
	writeStrings(&out, "NotServed", f.notServed)
	writeMask(&out, "Branches", f.branches)
	writeMask(&out, "Populated", f.populated)
	for _, req := range []struct {
		name string
		when map[string][]string
	}{{"CreateRequiredWhen", f.createWhen}, {"UpdateRequiredWhen", f.updateWhen}} {
		if len(req.when) == 0 {
			continue
		}
		fmt.Fprintf(&out, ", %s: []Requirement{", req.name)
		for _, branch := range slices.Sorted(maps.Keys(req.when)) {
			fmt.Fprintf(&out, "{When: %q", branch)
			writeList(&out, "Fields", slices.Sorted(slices.Values(req.when[branch])))
			out.WriteString("}, ")
		}
		out.WriteString("}")
	}
	if len(f.combinations) > 0 {
		out.WriteString(", Combinations: []Combination{\n")
		for _, when := range slices.Sorted(maps.Keys(f.combinations)) {
			fmt.Fprintf(&out, "{%q, %t},\n", when, f.combinations[when].Accepted)
		}
		out.WriteString("}")
	}
	return out.String()
}

func writeMask(out *bytes.Buffer, name string, mask uint64) {
	if mask != 0 {
		fmt.Fprintf(out, ", %s: %#x", name, mask)
	}
}

func writeList(out *bytes.Buffer, name string, values []string) {
	if len(values) > 0 {
		fmt.Fprintf(out, ", %s: []string{%s}", name, quotedList(values))
	}
}

func (f metaFacts) body() string {
	var out bytes.Buffer
	for _, flag := range []struct {
		name string
		set  bool
	}{
		{"RequiredOnCreate", f.required},
		{"ValueTried", f.valueTried},
		{"ReadOnly", f.readOnly},
		{"Discarded", f.discarded},
		{"AbsentWhenUnset", f.absent},
		{"NeverAssigned", f.never},
		{"Swept", f.swept},
		{"RefusedEverywhere", f.refusedAll},
	} {
		if flag.set {
			fmt.Fprintf(&out, ", %s: true", flag.name)
		}
	}
	if f.minItems != 0 {
		fmt.Fprintf(&out, ", MinItems: %d", f.minItems)
	}
	if f.rng != nil {
		fmt.Fprintf(&out, ", Range: &Range{%d, %d}", f.rng.Min, f.rng.Max)
	}
	if e := f.enum; e != nil {
		out.WriteString(", Enum: &Enum{")
		var parts []string
		if len(e.Accepted) > 0 {
			var pairs []string
			for _, sent := range slices.Sorted(maps.Keys(e.Accepted)) {
				pairs = append(pairs, fmt.Sprintf("{%q, %q}", sent, e.Accepted[sent]))
			}
			parts = append(parts, "Accepted: [][2]string{"+strings.Join(pairs, ", ")+"}")
		}
		if len(e.Refused) > 0 {
			parts = append(parts, "Refused: []string{"+quotedList(slices.Sorted(slices.Values(e.Refused)))+"}")
		}
		if len(e.Unmeasured) > 0 {
			parts = append(parts, "Unmeasured: []string{"+quotedList(slices.Sorted(slices.Values(e.Unmeasured)))+"}")
		}
		out.WriteString(strings.Join(parts, ", ") + "}")
	}
	if f.factory != nil {
		fmt.Fprintf(&out, ", FactoryDefault: %q, HasFactoryDefault: true", *f.factory)
	}
	writeStrings(&out, "Written", f.written)
	writeMask(&out, "DeclaredOn", f.declaredOn)
	writeMask(&out, "StoredOn", f.storedOn)
	writeMask(&out, "PopulatedOn", f.populatedOn)
	writeList(&out, "UISends", f.uiSends)
	if f.owns != nil {
		fmt.Fprintf(&out, ", Owns: []string{%s}", quotedList(slices.Sorted(slices.Values(f.owns))))
	}
	writeList(&out, "UOSExcludes", slices.Sorted(slices.Values(f.uosExcludes)))
	writeStrings(&out, "Mirrors", f.mirrors, "SideEffects", f.sideEffects,
		"Empty", f.empty, "Omit", f.omit, "Null", f.null)
	if len(f.emptyWhen) > 0 {
		out.WriteString(", EmptyWhen: []EmptyCase{")
		for _, when := range slices.Sorted(maps.Keys(f.emptyWhen)) {
			v := f.emptyWhen[when]
			fmt.Fprintf(&out, "{%q, %q, %q}, ", when, v.Empty, v.Omit)
		}
		out.WriteString("}")
	}
	return out.String()
}
