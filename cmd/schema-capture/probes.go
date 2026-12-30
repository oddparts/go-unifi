package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"oddparts.dev/go-unifi/internal/behavior"
)

// recorder is the function every probe writes the behaviour artifact with.
const recorder = "mergeBehaviorArtifact"

// recordingProbes names the integration tests that a run with these -run and
// -skip patterns selects and that can reach recorder.
func recordingProbes(root, run, skip string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(root, "integration", "*_test.go"))
	if err != nil {
		return nil, err
	}
	uses := map[string][]string{} // by function or method name
	tests := map[string]bool{}
	for _, name := range files {
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
				tests[fn.Name.Name] = true
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					uses[fn.Name.Name] = append(uses[fn.Name.Name], id.Name)
				}
				return true
			})
		}
	}
	runs, err := regexp.Compile(run)
	if err != nil {
		return nil, err
	}
	skips, err := regexp.Compile(skip)
	if err != nil {
		return nil, err
	}
	var probes []string
	for _, test := range slices.Sorted(maps.Keys(tests)) {
		if runs.MatchString(test) && (skip == "" || !skips.MatchString(test)) && reaches(uses, test, map[string]bool{}) {
			probes = append(probes, test)
		}
	}
	return probes, nil
}

func reaches(uses map[string][]string, name string, seen map[string]bool) bool {
	seen[name] = true
	return slices.ContainsFunc(uses[name], func(used string) bool {
		return used == recorder || !seen[used] && len(uses[used]) > 0 && reaches(uses, used, seen)
	})
}

var (
	testResultRe = regexp.MustCompile(`--- (PASS|FAIL|SKIP): (\S+)`)
	recordedRe   = regexp.MustCompile(regexp.QuoteMeta(behavior.RecordedMarker) + `(\S+)`)
)

// ranToTheEnd fails for each probe that go test's -v output does not show
// passing, or that skipped a part of itself without recording why.
func ranToTheEnd(output string, probes []string) error {
	passed, recorded := map[string]bool{}, map[string]bool{}
	var skipped, missing []string
	for _, m := range recordedRe.FindAllStringSubmatch(output, -1) {
		recorded[m[1]] = true
	}
	for _, m := range testResultRe.FindAllStringSubmatch(output, -1) {
		switch {
		case m[1] == "PASS":
			passed[m[2]] = true
		case m[1] == "SKIP" && !recorded[m[2]]:
			skipped = append(skipped, m[2])
		}
	}
	for _, probe := range probes {
		part := slices.ContainsFunc(skipped, func(s string) bool { return strings.HasPrefix(s, probe+"/") })
		if part || !passed[probe] && !recorded[probe] {
			missing = append(missing, probe)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("probes that did not run to the end:\n  %s", strings.Join(missing, "\n  "))
	}
	return nil
}
