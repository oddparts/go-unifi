package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/rebuild"
)

// git runs in root and returns what it printed.
func git(root string, args ...string) (string, error) {
	command := exec.Command("git", args...)
	command.Dir = root
	var out, problem strings.Builder
	command.Stdout, command.Stderr = &out, &problem
	if err := command.Run(); err != nil {
		return out.String(), fmt.Errorf("git %s: %w: %s", args[0], err, problem.String())
	}
	return strings.TrimSpace(out.String()), nil
}

// heldBy names the pushed branch whose capture came from the image digest, or
// nothing. The same request can arrive twice.
func heldBy(root, digest string) (string, error) {
	branches, err := git(root, "for-each-ref", "--format=%(refname)", "refs/remotes/origin")
	if err != nil {
		return "", err
	}
	for ref := range strings.Lines(branches) {
		ref = strings.TrimSpace(ref)
		if ref == "refs/remotes/origin/HEAD" {
			continue // another name for one of the others
		}
		source, err := git(root, "show", ref+":schemas/ARTIFACT")
		if err == nil && strings.Contains(source, "@"+digest+"?") {
			return strings.TrimPrefix(ref, "refs/remotes/origin/"), nil
		}
	}
	return "", nil
}

// proposal is a finished capture in the working tree of Root, to become a
// branch and a pull request into Base.
type proposal struct {
	Root, Base, BodyPath   string
	API, Repository, Token string
}

// isCaptureOutput reports whether -complete writes the file at path. A new schema
// document is not one: git ignores them, as they are not redistributed.
func isCaptureOutput(path string) bool {
	switch path {
	case "schemas/ARTIFACT", "schemas/GENERATED_SHA256", "schemas/SOURCE", "schemas/VERSION", "schemas/capture.lock.json",
		behavior.Path, behavior.MeasuredPath, seededImagePath, "meta/meta.generated.go", "unifi/devicestate_string.go":
		return true
	}
	dir, name := filepath.Split(path)
	switch dir {
	case "schemas/union/fields/":
		return strings.HasSuffix(name, ".json")
	case "unifi/", "unifi/settings/": // generation removes others, and checkGenerated finds later ones
		return strings.HasSuffix(name, ".generated.go")
	}
	return false
}

// checkGenerated fails if the generated files are not those of the last run.
func checkGenerated(root string) error {
	stamped, err := os.ReadFile(filepath.Join(root, "schemas", "GENERATED_SHA256"))
	if err != nil {
		return err
	}
	digest, err := rebuild.OutputDigest(root)
	if err == nil && digest != strings.TrimSpace(string(stamped)) {
		err = errors.New("the generated files are not as go generate left them")
	}
	return err
}

// captureChanges splits a list of paths that each end in NUL. It fails on one the
// capture does not write: it would end up in a public pull request.
func captureChanges(list string) ([]string, error) {
	paths := strings.FieldsFunc(list, func(r rune) bool { return r == 0 })
	var others []string
	for _, path := range paths {
		if !isCaptureOutput(path) {
			others = append(others, path)
		}
	}
	if len(others) > 0 {
		return nil, fmt.Errorf("the capture did not make these changes, so remove them first: %s", strings.Join(others, ", "))
	}
	return paths, nil
}

// commitCapture commits what the capture changed in root on top of base, and
// returns the commit. A hook can add to a commit, so it must hold what was staged,
// and another process can stage a file, so that must be the capture alone.
func commitCapture(root, base string, changed []string, message ...string) (string, error) {
	// Without -f git refuses even a tracked file in a directory it ignores.
	if _, err := git(root, append([]string{"add", "-f", "--"}, changed...)...); err != nil {
		return "", err
	}
	checked, err := git(root, "write-tree")
	if err != nil {
		return "", err
	}
	if _, err := git(root, append([]string{"commit", "-q"}, message...)...); err != nil {
		return "", err
	}
	line, err := git(root, "rev-list", "--parents", "-n1", "HEAD")
	if err != nil {
		return "", err
	}
	commit, parents, _ := strings.Cut(line, " ")
	if parents != base {
		return "", fmt.Errorf("the commit %s is not directly on %s", commit, base)
	}
	tree, err := git(root, "rev-parse", commit+"^{tree}")
	if err == nil && tree != checked {
		err = fmt.Errorf("the commit %s is not what was checked: did a hook change it?", commit)
	}
	if err != nil {
		return "", err
	}
	committed, err := git(root, "diff-tree", "-r", "--no-renames", "--name-only", "-z", base, commit)
	for path := range strings.FieldsFuncSeq(committed, func(r rune) bool { return r == 0 }) {
		if !slices.Contains(changed, path) {
			return "", fmt.Errorf("the commit %s has %s, which the capture did not change", commit, path)
		}
	}
	return commit, err
}

// propose pushes the capture to a branch named for its release and base, and
// opens the pull request. It never writes to a branch that is already there.
// The branch is "" when the capture changes nothing.
func propose(ctx context.Context, client *http.Client, p proposal) (string, error) {
	// Any other commit of HEAD would be published along with the capture.
	head, err := git(p.Root, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	tip, err := git(p.Root, "ls-remote", "origin", "refs/heads/"+p.Base)
	if err != nil {
		return "", err
	}
	if base, _, _ := strings.Cut(tip, "\t"); base != head {
		return "", fmt.Errorf("HEAD is %s and %s is %q: capture on the branch as it is now", head, p.Base, base)
	}
	// The commit would take these along, even one that is no longer on disk.
	staged, err := git(p.Root, "diff", "--cached", "--name-only", "HEAD")
	if err != nil {
		return "", err
	}
	if staged != "" {
		return "", fmt.Errorf("these changes are staged already, so unstage them first: %s", strings.ReplaceAll(staged, "\n", ", "))
	}
	tracked, err := git(p.Root, "diff", "--name-only", "--no-renames", "-z", "HEAD")
	if err != nil {
		return "", err
	}
	untracked, err := git(p.Root, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return "", err
	}
	changed, err := captureChanges(tracked + untracked)
	if err != nil || len(changed) == 0 {
		return "", err
	}
	if err := checkGenerated(p.Root); err != nil {
		return "", err
	}
	read := func(path string) (string, error) {
		raw, err := os.ReadFile(path)
		return strings.TrimSpace(string(raw)), err
	}
	version, err := read(filepath.Join(p.Root, "schemas", "VERSION"))
	if err != nil {
		return "", err
	}
	source, err := read(filepath.Join(p.Root, "schemas", "ARTIFACT"))
	if err != nil {
		return "", err
	}
	body, err := read(p.BodyPath)
	if err != nil {
		return "", err
	}

	branch := "schema-update-" + version + "-" + strings.ReplaceAll(p.Base, "/", "-")
	existing, err := git(p.Root, "ls-remote", "origin", "refs/heads/"+branch)
	if err != nil {
		return "", err
	}
	if existing != "" {
		return "", fmt.Errorf("%s already holds another capture of %s: merge or delete it, then capture again", branch, version)
	}
	pushed, err := commitCapture(p.Root, head, changed,
		"-m", "schemas: capture UniFi Network "+version, "-m", "Regenerated from "+source)
	if err != nil {
		return "", err
	}
	// The empty lease refuses a branch that appeared since the look above.
	if _, err := git(p.Root, "push", "-q", "--force-with-lease=refs/heads/"+branch+":", "origin", pushed+":refs/heads/"+branch); err != nil {
		return "", err
	}
	refused, err := p.open(ctx, client, branch, "Update to UniFi Network "+version, body)
	if err == nil {
		return branch, nil
	}
	if !refused {
		return "", fmt.Errorf("%w: a pull request may exist, so %s stays; open one from it or delete it", err, branch)
	}
	// Left behind, the branch would make the next request a duplicate. The lease
	// keeps it if somebody has pushed to it.
	if _, undo := git(p.Root, "push", "-q", "--force-with-lease=refs/heads/"+branch+":"+pushed, "origin", ":refs/heads/"+branch); undo != nil {
		return "", fmt.Errorf("%w (and %s stays: %w)", err, branch, undo)
	}
	return "", err
}

// open makes the REST call GitHub and Forgejo share. refused says that the forge
// turned it down, so that there is no pull request.
func (p proposal) open(ctx context.Context, client *http.Client, branch, title, body string) (refused bool, err error) {
	payload, err := json.Marshal(map[string]string{"title": title, "head": branch, "base": p.Base, "body": body})
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.API+"/repos/"+p.Repository+"/pulls", bytes.NewReader(payload))
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "token "+p.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("open the pull request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		answer, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		// Forgejo answers 409 to a second request for a branch, and GitHub 422.
		unclear := readErr != nil || resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode == http.StatusConflict ||
			strings.Contains(strings.ToLower(string(answer)), "already exists")
		return resp.StatusCode/100 == 4 && !unclear,
			fmt.Errorf("open the pull request: HTTP %s: %s", resp.Status, answer)
	}
	return false, nil
}

// setOutput hands a value to the later steps of a workflow job.
func setOutput(name, value string) error {
	path := os.Getenv("GITHUB_OUTPUT")
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "%s=%s\n", name, value)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
