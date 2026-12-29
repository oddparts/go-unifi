package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// The controller's validators are a published surface: consumers build their
// own validation from them, and at least one downstream provider derives
// plan-time rules directly. A pattern that changes can start refusing a value
// it used to accept, which breaks that consumer -- and apidiff sees none of
// it, because the Go API and the always-serialized field set are both
// unchanged when only a pattern string moves.
//
// v1.111.0 is the case in point: `ax.25` gained the escape its dot always
// needed, which narrowed FirewallPolicy.protocol from accepting `axX25` to
// refusing it. Correct, and invisible to every other guard here.

// validatorPatterns reads the pattern the generator writes beside each field
// of the generated types under root, keyed "Type.wire_name". Every release has
// that comment, whichever table published the patterns.
func validatorPatterns(root string) (map[string]string, bool, error) {
	out := map[string]string{}
	found := false
	for _, pkg := range floorDirs {
		files, err := filepath.Glob(filepath.Join(root, pkg.dir, "*.generated.go"))
		if err != nil {
			return nil, false, err
		}
		for _, name := range files {
			file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				return nil, false, fmt.Errorf("parse %s: %w", name, err)
			}
			found = true
			collectPatterns(file, pkg.prefix, out)
		}
	}
	return out, found, nil
}

func collectPatterns(file *ast.File, prefix string, out map[string]string) {
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		structType, ok := spec.Type.(*ast.StructType)
		// A patch or a create repeats the rules of the type it writes.
		if !ok || strings.HasSuffix(spec.Name.Name, "Patch") || strings.HasSuffix(spec.Name.Name, "Create") {
			return true
		}
		for _, field := range structType.Fields.List {
			if field.Tag == nil || field.Comment == nil {
				continue
			}
			tag, err := strconv.Unquote(field.Tag.Value)
			if err != nil {
				continue
			}
			wire, _, _ := strings.Cut(structTag(tag, "json"), ",")
			pattern := strings.TrimSpace(strings.TrimPrefix(field.Comment.List[0].Text, "//"))
			if wire != "" && pattern != "" {
				out[prefix+spec.Name.Name+"."+wire] = pattern
			}
		}
		return true
	})
}

// validatorSurfaceDelta compares the published validators in baseTree against
// the working tree.
func validatorSurfaceDelta(baseTree string) (changed, added, removed []string, err error) {
	baseTable, baseFound, err := validatorPatterns(baseTree)
	if err != nil {
		return nil, nil, nil, err
	}
	currentTable, _, err := validatorPatterns(".")
	if err != nil {
		return nil, nil, nil, err
	}
	if !baseFound {
		// The baseline has no generated types; there is nothing to compare
		// against, which is not the same as nothing having changed.
		return nil, nil, nil, nil
	}
	for key, basePattern := range baseTable {
		currentPattern, still := currentTable[key]
		switch {
		case !still:
			removed = append(removed, key)
		case currentPattern != basePattern:
			changed = append(changed, fmt.Sprintf("%s\n    was %s\n    now %s", key, basePattern, currentPattern))
		}
	}
	for key := range currentTable {
		if _, had := baseTable[key]; !had {
			added = append(added, key)
		}
	}
	sort.Strings(changed)
	sort.Strings(added)
	sort.Strings(removed)
	return changed, added, removed, nil
}

func validatorSection(base string, changed, added, removed []string) string {
	if len(changed) == 0 && len(added) == 0 && len(removed) == 0 {
		return fmt.Sprintf("No validator changes against `%s`: every published pattern is unchanged.", orNone(base))
	}
	var section strings.Builder
	fmt.Fprintf(&section, "**Validator surface** vs `%s` (patterns consumers derive their own validation from):\n\n```\n", base)
	for _, line := range changed {
		fmt.Fprintf(&section, "~ %s\n", line)
	}
	for _, key := range added {
		fmt.Fprintf(&section, "+ %s\n", key)
	}
	for _, key := range removed {
		fmt.Fprintf(&section, "- %s\n", key)
	}
	section.WriteString("```\n")
	if len(changed) > 0 {
		section.WriteString("~ a changed pattern may refuse a value it used to accept. " +
			"Which direction it moved is not decided here -- compare them and say so in the " +
			"release notes, because a consumer deriving this validator inherits the change.\n")
	}
	if len(removed) > 0 {
		section.WriteString("- a removed pattern leaves a consumer with no rule where it had one\n")
	}
	return strings.TrimRight(section.String(), "\n")
}
