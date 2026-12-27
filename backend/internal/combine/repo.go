package combine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const branch = "refs/heads/main"

// errBehind means that the other computer uploaded something first.
var errBehind = errors.New("the other computer was faster")

// repo is a local copy, without working files, of the private repository. Only encrypted files go into it.
type repo struct{ dir, url string }

func openRepo(ctx context.Context, dir, url string) (*repo, error) {
	r := &repo{dir, url}
	if _, err := os.Stat(filepath.Join(dir, "HEAD")); errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("create %s: %w", dir, err)
		}
		if _, err := r.git(ctx, nil, nil, "init", "-q", "--bare"); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, fmt.Errorf("open %s: %w", dir, err)
	}
	return r, nil
}

// git runs one command of Git in the repository.
func (r *repo) git(ctx context.Context, env []string, in []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--git-dir", r.dir}, args...)...) //nolint:gosec // the arguments are ours
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "GIT_") && !strings.HasPrefix(v, "GIT_SSH") || strings.HasPrefix(v, "SYNC_PASSWORD=") || strings.HasPrefix(v, "SITE_PASSWORD=")
	}), "GIT_TERMINAL_PROMPT=0")
	cmd.Env = append(cmd.Env, env...)
	cmd.Stdin = bytes.NewReader(in)
	var problem bytes.Buffer
	cmd.Stderr = &problem
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(problem.String()))
	}
	return out, nil
}

// remoteHead returns the newest version, or nothing while the repository is empty.
func (r *repo) remoteHead(ctx context.Context) (string, error) {
	out, err := r.git(ctx, nil, nil, "ls-remote", "--heads", "--", r.url)
	if err != nil {
		return "", fmt.Errorf("reach the sync repository: %w", err)
	}
	lines := strings.Fields(string(out)) // commit, branch, commit, branch…
	for i := 1; i < len(lines); i += 2 {
		if lines[i] == branch {
			return lines[i-1], nil
		}
	}
	if len(lines) > 0 {
		return "", errForeign
	}
	return "", nil
}

var errForeign = errors.New("SYNC_REPO holds something else. It must be a private repository only for the sync, empty at first")

// fetch downloads the newest version and returns its commit, or nothing while the repository is empty.
func (r *repo) fetch(ctx context.Context) (string, error) {
	head, err := r.remoteHead(ctx)
	if err != nil || head == "" {
		return "", err
	}
	if _, err := r.git(ctx, nil, nil, "fetch", "-q", "--no-tags", "--", r.url, "+"+branch+":"+branch); err != nil {
		return "", err
	}
	out, err := r.git(ctx, nil, nil, "rev-parse", branch)
	return strings.TrimSpace(string(out)), err
}

// contains reports whether head was made after commit. Data of an older repository says nothing about this one.
func (r *repo) contains(ctx context.Context, commit, head string) bool {
	_, err := r.git(ctx, nil, nil, "merge-base", "--is-ancestor", commit, head)
	return err == nil
}

func (r *repo) names(ctx context.Context, commit string) (map[string]bool, error) {
	out, err := r.git(ctx, nil, nil, "ls-tree", "-r", "--name-only", commit)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, name := range strings.Fields(string(out)) {
		names[name] = true
	}
	return names, nil
}

func (r *repo) file(ctx context.Context, commit, name string) ([]byte, error) {
	return r.git(ctx, nil, nil, "cat-file", "blob", commit+":"+name)
}

// push adds a version after head with the files that fill adds, and uploads it. It never replaces what somebody else uploaded.
func (r *repo) push(ctx context.Context, head string, fill func(add func(name string, data []byte) error) error) (string, error) {
	work, err := os.MkdirTemp(r.dir, "index-")
	if err != nil {
		return "", fmt.Errorf("prepare upload: %w", err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(work, "index"),
		"GIT_AUTHOR_NAME=sync", "GIT_AUTHOR_EMAIL=sync@localhost", "GIT_COMMITTER_NAME=sync", "GIT_COMMITTER_EMAIL=sync@localhost"}
	run := func(in []byte, args ...string) (string, error) {
		out, err := r.git(ctx, env, in, args...)
		return strings.TrimSpace(string(out)), err
	}
	commit := []string{"commit-tree", "--no-gpg-sign", "-m", "Sync"}
	if head != "" {
		if _, err := run(nil, "read-tree", head); err != nil {
			return "", err
		}
		commit = append(commit, "-p", head)
	}
	if err := fill(func(name string, data []byte) error {
		blob, err := run(data, "hash-object", "-w", "--stdin")
		if err != nil {
			return err
		}
		_, err = run(nil, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+name)
		return err
	}); err != nil {
		return "", err
	}
	tree, err := run(nil, "write-tree")
	if err != nil {
		return "", err
	}
	id, err := run(nil, append(commit, tree)...)
	if err != nil {
		return "", err
	}
	if _, err := run(nil, "push", "-q", "--", r.url, id+":"+branch); err != nil {
		if now, e := r.remoteHead(ctx); e == nil && now != head {
			return "", errBehind
		}
		return "", fmt.Errorf("upload: %w", err)
	}
	_, err = run(nil, "update-ref", branch, id)
	return id, err
}
