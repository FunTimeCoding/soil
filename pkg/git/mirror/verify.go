package mirror

import (
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5"
	"slices"
)

func (m *Mirror) verify(r *git.Repository) error {
	remote, e := r.Remote(constant.OriginRemote)

	if e != nil {
		return e
	}

	if !slices.Contains(remote.Config().URLs, m.locator) {
		return conflict.Format(
			constant.MirrorForeignFormat,
			m.directory,
			m.locator,
		)
	}

	w, f := r.Worktree()

	if f != nil {
		return f
	}

	status, g := w.Status()

	if g != nil {
		return g
	}

	if !status.IsClean() {
		return conflict.Format(constant.MirrorChangedFormat, m.directory)
	}

	return nil
}
