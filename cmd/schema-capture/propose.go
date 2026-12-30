package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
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

// propose pushes the capture to a branch named for its release and base, and
// opens the pull request. It never writes to a branch that is already there.
// The branch is "" when the capture changes nothing.
func propose(ctx context.Context, client *http.Client, p proposal) (string, error) {
	changed, err := git(p.Root, "status", "--porcelain")
	if err != nil || changed == "" {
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
	for _, args := range [][]string{
		{"add", "-A"},
		{"commit", "-q", "-m", "schemas: capture UniFi Network " + version, "-m", "Regenerated from " + source},
		// The empty lease refuses a branch that appeared since the look above.
		{"push", "-q", "--force-with-lease=refs/heads/" + branch + ":", "origin", "HEAD:refs/heads/" + branch},
	} {
		if _, err := git(p.Root, args...); err != nil {
			return "", err
		}
	}
	pushed, err := git(p.Root, "rev-parse", "HEAD")
	if err != nil {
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
