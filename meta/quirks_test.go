package meta_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/meta"
)

// measuredQuirks reads each quirk off the generated data for one release.
func measuredQuirks(release string) meta.Quirks {
	var q meta.Quirks
	for _, r := range meta.Resources {
		for _, m := range r.Measured {
			if !m.Releases.Has(release) {
				continue
			}
			if m.NotServed != "" {
				q.NotServed = append(q.NotServed, r.GoType)
			}
			for _, req := range m.CreateRequiredWhen {
				if r.GoType == "Network" && req.When == "purpose=wan" {
					q.WANLoadBalanceTypeRequired = slices.Contains(req.Fields, "wan_load_balance_type")
				}
			}
			for _, req := range m.UpdateRequiredWhen {
				if r.GoType == "IgmpSnooping" && req.When == "enabled=true,querier_mode=PRIMARY_AND_FAILOVER" {
					q.IGMPPrimaryQuerierRequired = slices.Contains(req.Fields, "primary_querier")
				}
			}
		}
	}
	at := func(goType string, path ...string) meta.Measured {
		fields, _ := meta.Lookup("unifi", goType)
		var f meta.FieldMeta
		for _, wire := range path {
			f = fields[slices.IndexFunc(fields, func(f meta.FieldMeta) bool { return f.Wire == wire })]
			fields = f.Fields
		}
		for _, m := range f.Measured {
			if m.Releases.Has(release) {
				return m
			}
		}
		return meta.Measured{}
	}
	if index := at("Nat", "rule_index"); index.NeverAssigned && index.Range != nil {
		q.NATRuleIndex = *index.Range
	}
	if enum := at("FirewallPolicy", "source", "matching_target").Enum; enum != nil {
		for _, pair := range enum.Accepted {
			q.ExternalSourceAccepted = q.ExternalSourceAccepted || pair[0] == "EXTERNAL_SOURCE"
		}
	}
	return q
}

func TestQuirksMatchTheMeasuredData(t *testing.T) {
	for _, release := range meta.ReleaseNames {
		got, err := meta.QuirksFor(release)
		if err != nil {
			t.Fatal(err)
		}
		if want := measuredQuirks(release); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: QuirksFor = %+v, measured %+v", release, got, want)
		}
	}
}

func TestQuirksForFollowsTheMajor(t *testing.T) {
	for version, like := range map[string]string{
		"10.0.162": "10.6.109",
		"10.9":     "10.6.109",
		"11.0.104": "11.1.61",
		"11.9.999": "11.1.61",
		"11":       "11.1.61",
	} {
		got, err := meta.QuirksFor(version)
		want, _ := meta.QuirksFor(like)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("QuirksFor(%q) = %+v, %v; want %s's", version, got, err, like)
		}
	}
	for _, version := range []string{"", "9.5.21", "12.0.1", "1.0", "110.1", "v11.1.61", "11-beta", "latest"} {
		if got, err := meta.QuirksFor(version); err == nil || !reflect.DeepEqual(got, meta.Quirks{}) {
			t.Errorf("QuirksFor(%q) = %+v, %v; want an error and no quirks", version, got, err)
		}
	}
}

// Runtime users of unifi must not link meta, and meta must stay plain data.
func TestImports(t *testing.T) {
	imports := func(dir string) (found []string, files int) {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			files++
			for _, i := range f.Imports {
				found = append(found, strings.Trim(i.Path.Value, `"`))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return found, files
	}
	if found, files := imports("."); len(found) > 0 || files < 3 {
		t.Errorf("meta (%d files) imports %v", files, found)
	}
	found, files := imports("../unifi")
	if slices.Contains(found, "oddparts.dev/go-unifi/meta") || files < 50 {
		t.Errorf("unifi (%d files) imports meta", files)
	}
}
