package mirror

import (
	"context"
	"errors"
	"fmt"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
)

func (m *Mirror) update(
	x context.Context,
	r *git.Repository,
) error {
	remote := plumbing.NewRemoteReferenceName(constant.OriginRemote, m.branch)
	e := r.FetchContext(
		x,
		&git.FetchOptions{
			RemoteName: constant.OriginRemote,
			Auth:       m.authentication(),
			RefSpecs: []config.RefSpec{
				config.RefSpec(
					fmt.Sprintf(
						constant.ReferenceSpecFormat,
						plumbing.NewBranchReferenceName(m.branch),
						remote,
					),
				),
			},
			Force: true,
		},
	)

	if e != nil && !errors.Is(e, git.NoErrAlreadyUpToDate) {
		return e
	}

	reference, f := r.Reference(remote, true)

	if f != nil {
		return f
	}

	w, g := r.Worktree()

	if g != nil {
		return g
	}

	return w.Reset(
		&git.ResetOptions{Commit: reference.Hash(), Mode: git.HardReset},
	)
}
