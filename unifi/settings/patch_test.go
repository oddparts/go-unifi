package settings

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Every writable section has an XPatch with X's fields, names and types, under
// the key GetSettingKey gives X. Read from source, so a new section is covered.
func TestEverySettingHasAMatchingPatch(t *testing.T) {
	sections, keys := parseSettingsRegistry(t)
	structs, patchKeys := parsePatches(t)

	for _, name := range sections {
		patch, ok := structs[name+"Patch"]
		if _, unwritable := unregisteredSettingTypes[name]; unwritable {
			if ok {
				t.Errorf("%sPatch exists, but %s has no measured key", name, name)
			}
			continue
		}
		if !ok {
			t.Errorf("setting type %s has no %sPatch", name, name)
			continue
		}
		if got := patchKeys[name+"Patch"]; got != keys[name] {
			t.Errorf("%sPatch.SettingKey() = %q, GetSettingKey gives %q", name, got, keys[name])
		}
		want := map[string]string{}
		for _, f := range structs[name].Fields.List {
			if len(f.Names) == 0 {
				continue // BaseSetting addresses the section.
			}
			wire, opts := jsonTag(t, f)
			if strings.Contains(opts, "string") {
				t.Errorf("%s.%s is quoted on the wire, which its patch would not be", name, f.Names[0])
			}
			typ := types.ExprString(f.Type)
			if elem, isSlice := strings.CutPrefix(typ, "[]"); isSlice {
				typ = "types.OptSlice[" + elem + "]"
			} else {
				typ = "types.Opt[" + strings.TrimPrefix(typ, "*") + "]"
			}
			want[f.Names[0].Name] = wire + " " + typ
		}
		got := map[string]string{}
		for _, f := range patch.Fields.List {
			wire, opts := jsonTag(t, f)
			if opts != "omitzero" {
				t.Errorf("%sPatch.%s is tagged %s", name, f.Names[0], f.Tag.Value)
			}
			got[f.Names[0].Name] = wire + " " + types.ExprString(f.Type)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%sPatch is\n%v\nwant\n%v", name, got, want)
		}
	}
}

func jsonTag(t *testing.T, f *ast.Field) (wire, opts string) {
	t.Helper()
	tag, err := strconv.Unquote(f.Tag.Value)
	if err != nil {
		t.Fatal(err)
	}
	wire, opts, _ = strings.Cut(reflect.StructTag(tag).Get("json"), ",")
	return wire, opts
}

// parsePatches returns the package's structs and what each SettingKey returns.
func parsePatches(t *testing.T) (map[string]*ast.StructType, map[string]string) {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	structs, keys := map[string]*ast.StructType{}, map[string]string{}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), entry.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.TypeSpec:
				if st, ok := node.Type.(*ast.StructType); ok {
					structs[node.Name.Name] = st
				}
			case *ast.FuncDecl:
				if node.Name.Name != "SettingKey" || node.Recv == nil {
					return false
				}
				recv := strings.TrimPrefix(types.ExprString(node.Recv.List[0].Type), "*")
				ret, ok := node.Body.List[0].(*ast.ReturnStmt)
				if !ok {
					t.Fatalf("%s.SettingKey is not a plain return", recv)
				}
				keys[recv], err = strconv.Unquote(types.ExprString(ret.Results[0]))
				if err != nil {
					t.Fatalf("%s.SettingKey: %v", recv, err)
				}
			}
			return true
		})
	}
	return structs, keys
}
