package git

import (
	"fmt"
	"github.com/go-git/go-git/v5"
	"path/filepath"
)

func worktreeScope(
	r *git.Repository,
	path string,
) (string, error) {
	t, e := r.Worktree()

	if e != nil {
		return "", e
	}

	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("worktree path is not absolute: %s", path)
	}

	directory, g := filepath.EvalSymlinks(path)

	if g != nil {
		return "", g
	}

	root, h := filepath.EvalSymlinks(t.Filesystem.Root())

	if h != nil {
		return "", h
	}

	scope, i := filepath.Rel(root, directory)

	if i != nil {
		return "", i
	}

	return filepath.ToSlash(scope), nil
}
