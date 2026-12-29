package meta_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/meta"
	"oddparts.dev/go-unifi/unifi"
	"oddparts.dev/go-unifi/unifi/settings"
	"oddparts.dev/go-unifi/wirecontract"
)

type node struct {
	id       string // package.GoType.wire.path
	resource *meta.ResourceMeta
	field    *meta.FieldMeta
}

// tree is meta indexed by the keys the older tables use.
type tree struct {
	t      *testing.T
	nodes  []node
	byID   map[string]*meta.FieldMeta
	byType map[string][]string // table key -> ids of the objects of that type
}

func newTree(t *testing.T) *tree {
	tr := &tree{t: t, byID: map[string]*meta.FieldMeta{}, byType: map[string][]string{}}
	var walk func(r *meta.ResourceMeta, id string, fields []meta.FieldMeta)
	walk = func(r *meta.ResourceMeta, id string, fields []meta.FieldMeta) {
		for i := range fields {
			f := &fields[i]
			child := id + "." + f.Wire
			if _, dup := tr.byID[child]; dup {
				t.Fatalf("meta lists %s twice", child)
			}
			tr.byID[child] = f
			tr.nodes = append(tr.nodes, node{child, r, f})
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

// ids resolves a table's type name and dotted path.
func (tr *tree) ids(key, path string) []string {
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

type facts map[string]bool

func (f facts) add(ids []string, release, family string, value any) {
	for _, id := range ids {
		f[fmt.Sprintf("%s %s %s %v", release, family, id, value)] = true
	}
}

func same(t *testing.T, got, want facts) {
	t.Helper()
	var diff []string
	for line := range got {
		if !want[line] {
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

func constraint(pattern string, values []string, ints []int64, lo, hi int64, bounded bool, minLen, maxLen int64, length bool) string {
	return fmt.Sprintf("%q %q %v %d %d %t %d %d %t", pattern, values, ints, lo, hi, bounded, minLen, maxLen, length)
}

// TestStructureMatchesTheWireContract covers every wire type the contract
// publishes, both ways.
func TestStructureMatchesTheWireContract(t *testing.T) {
	contract, err := wirecontract.Load()
	if err != nil {
		t.Fatal(err)
	}
	embedded := map[string]bool{}
	for _, typ := range contract.Types {
		for _, e := range typ.Embeds {
			embedded[typ.Package+"."+e] = true
		}
	}
	seen := 0
	for key, typ := range contract.Types {
		if strings.HasSuffix(typ.GoName, "Create") || embedded[key] {
			continue
		}
		fields, ok := meta.Lookup(typ.Package, typ.GoName)
		if !ok {
			t.Errorf("meta has no %s.%s", typ.Package, typ.GoName)
			continue
		}
		seen++
		modelled := map[string]string{}
		for _, f := range fields {
			if f.GoName != "" && f.Embedded == "" {
				modelled[f.Wire] = fmt.Sprintf("%s pointer=%t envelope=%t", f.GoName, f.Pointer, f.Envelope)
			}
		}
		want := map[string]string{}
		for _, f := range typ.Fields {
			want[f.Wire] = fmt.Sprintf("%s pointer=%t envelope=%t", f.GoName, strings.HasPrefix(f.GoType, "*"), f.Envelope)
		}
		if !maps.Equal(modelled, want) {
			t.Errorf("%s.%s: meta has %v, contract %v", typ.Package, typ.GoName, modelled, want)
		}
	}
	if seen < 200 {
		t.Errorf("compared %d types", seen)
	}
}

func TestStaticFactsMatchTheTables(t *testing.T) {
	tr := newTree(t)

	got, want := facts{}, facts{}
	for _, n := range tr.nodes {
		if c := n.field.Constraint; c != nil {
			got.add([]string{n.id}, "", "constraint", constraint(c.Pattern, c.Values, c.Int64Values,
				c.Min, c.Max, c.HasBounds, c.MinLength, c.MaxLength, c.HasLength))
		}
		if n.field.Since != "" || n.field.Until != "" {
			got.add([]string{n.id}, "", "lifecycle", n.field.Since+"/"+n.field.Until)
		}
		if n.field.Sensitive {
			got.add([]string{n.id}, "", "sensitive", true)
		}
		wire := n.id[strings.LastIndex(n.id, ".")+1:]
		if n.field.GoName != "" && slices.Contains(unifi.SensitiveFieldsByCollection[n.resource.Collection], wire) {
			want.add([]string{n.id}, "", "sensitive", true)
		}
	}
	for _, r := range meta.Resources {
		if r.Since != "" || r.Until != "" {
			got.add([]string{r.Package + "." + r.GoType}, "", "lifecycle", r.Since+"/"+r.Until)
		}
		if c, ok := unifi.ResourceCollections[r.GoType]; ok && r.Package == "unifi" && c != r.Collection {
			t.Errorf("%s: collection %q, want %q", r.GoType, r.Collection, c)
		}
	}
	for key, byWire := range unifi.FieldConstraints {
		for wire, c := range byWire {
			want.add(tr.ids(key, wire), "", "constraint", constraint(c.Pattern, c.Values, c.Int64Values,
				c.Min, c.Max, c.HasBounds, c.MinLength, c.MaxLength, c.HasLength))
		}
	}
	for key, byWire := range settings.FieldConstraints {
		for wire, c := range byWire {
			want.add(tr.ids(key, wire), "", "constraint", constraint(c.Pattern, c.Values, c.Int64Values,
				c.Min, c.Max, c.HasBounds, c.MinLength, c.MaxLength, c.HasLength))
		}
	}
	for key, byPath := range unifi.FieldLifecycle {
		for path, l := range byPath {
			want.add(tr.ids(key, path), "", "lifecycle", l.Since+"/"+l.Until)
		}
	}
	same(t, got, want)
}

// TestMeasuredFactsMatchTheReleaseTables compares every per-release fact meta
// carries with the table or artifact it came from.
func TestMeasuredFactsMatchTheReleaseTables(t *testing.T) {
	tr := newTree(t)
	got, want := facts{}, facts{}

	branchNames := func(r *meta.ResourceMeta, set meta.BranchSet) []string {
		var out []string
		for i, b := range r.Branches {
			if set&(1<<i) != 0 {
				out = append(out, b)
			}
		}
		return sorted(out)
	}
	releases := func(set meta.Releases) []string {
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
			for _, rel := range releases(m.Releases) {
				if m.NotServed != "" {
					got.add(id, rel, "not_served", m.NotServed)
				}
				if m.Branches != 0 {
					got.add(id, rel, "branches", branchNames(r, m.Branches))
				}
				for _, req := range m.CreateRequiredWhen {
					got.add(id, rel, "create_when "+req.When, req.Fields)
				}
				for _, req := range m.UpdateRequiredWhen {
					got.add(id, rel, "update_when "+req.When, req.Fields)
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
			for _, rel := range releases(m.Releases) {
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
					add(true, "enum", fmt.Sprint(accepted, e.Refused, e.Unmeasured))
				}
				add(m.ValueTried, "value_tried", true)
				add(m.ReadOnly, "read_only", true)
				add(m.Discarded, "discarded", true)
				add(m.AbsentWhenUnset, "absent", true)
				add(m.NeverAssigned, "never_assigned", true)
				add(m.HasFactoryDefault, "factory_default", m.FactoryDefault)
				add(m.Written != "", "written", m.Written)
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
	for _, r := range unifi.BehaviorByRelease {
		rel := r.Release
		each(rel, "required", r.RequiredOnCreate)
		each(rel, "read_only", r.ReadOnly)
		each(rel, "absent", r.AbsentWhenUnset)
		each(rel, "never_assigned", r.NeverAssigned)
		for key, v := range r.NotServed {
			want.add(typeID(key), rel, "not_served", v)
		}
		for key, v := range r.Branches {
			want.add(typeID(key), rel, "branches", sorted(v))
		}
		for key, when := range r.RequiredOnCreateWhen {
			for b, f := range when {
				want.add(typeID(key), rel, "create_when "+b, f)
			}
		}
		for key, when := range r.RequiredOnUpdateWhen {
			for b, f := range when {
				want.add(typeID(key), rel, "update_when "+b, f)
			}
		}
		for key, byPath := range r.FieldRanges {
			for p, v := range byPath {
				want.add(tr.ids(key, p), rel, "range", &meta.Range{Min: v.Min, Max: v.Max})
			}
		}
		for key, byPath := range r.FieldEnums {
			for p, v := range byPath {
				accepted := v.Accepted
				if accepted == nil {
					accepted = map[string]string{}
				}
				want.add(tr.ids(key, p), rel, "enum", fmt.Sprint(accepted, v.Refused, v.Unmeasured))
			}
		}
		for key, byPath := range r.ValueVerdicts {
			for p := range byPath {
				want.add(tr.ids(key, p), rel, "value_tried", true)
			}
		}
		for key, byPath := range r.FactoryDefaults {
			for p, v := range byPath {
				want.add(tr.ids(key, p), rel, "factory_default", v)
			}
		}
		for key, byPath := range r.StoredWhenWritten {
			for p, v := range byPath {
				verdict, _, _ := strings.Cut(v, " (")
				want.add(tr.ids(key, p), rel, "written", verdict)
			}
		}
		for key, byPath := range r.AppliesWhen {
			for p, v := range byPath {
				want.add(tr.ids(key, p), rel, "applies", sorted(v))
			}
		}
		for key, byBranch := range r.ControllerPopulates {
			for b, paths := range byBranch {
				want.add(typeID(key), rel, "measured_populates", b)
				for _, p := range paths {
					want.add(tr.ids(key, p), rel, "populates", b)
				}
			}
		}
		for key, byPath := range r.UISendsWhen {
			for p, conditions := range byPath {
				var when []string
				for _, c := range conditions {
					var pairs []string
					for _, k := range slices.Sorted(maps.Keys(c)) {
						pairs = append(pairs, k+"="+c[k])
					}
					when = append(when, strings.Join(pairs, ","))
				}
				want.add(tr.ids(key, p), rel, "ui_sends", when)
			}
		}
		for key, byPath := range r.Mirrors {
			for p, v := range byPath {
				want.add(tr.ids(key, p), rel, "mirrors", v)
			}
		}
		for key, byPath := range r.SideEffects {
			for p, v := range byPath {
				want.add(tr.ids(key, p), rel, "side_effects", v)
			}
		}
	}

	for _, r := range unifi.PreferenceOwnedFieldsByRelease {
		for key, prefs := range r.Fields {
			for _, p := range prefs {
				path := p.Mode
				if p.Container != "" {
					path = p.Container + "." + p.Mode
				}
				want.add(tr.ids(key, path), r.Release, "owns", fmt.Sprint(sorted(p.Owns), sorted(p.UOSExcludes)))
			}
		}
	}

	// Four families have no Go table and are read from the artifacts.
	for _, r := range unifi.BehaviorByRelease {
		a, ok, err := behavior.LoadAt("..", r.Artifact)
		if err != nil || !ok {
			t.Fatalf("read %s: %v", r.Artifact, err)
		}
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
	}
	same(t, got, want)
}
