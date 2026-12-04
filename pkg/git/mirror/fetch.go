package mirror

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
)

func (m *Mirror) Fetch(x context.Context) error {
	if m.locator == "" {
		return nil
	}

	r, e := git.PlainOpen(m.directory)

	if e != nil {
		return e
	}

	f := r.FetchContext(
		x,
		&git.FetchOptions{
			RemoteName: constant.OriginRemote,
			Auth:       m.authentication(),
			RefSpecs: []config.RefSpec{
				constant.BranchesSpec,
				constant.MergeRequestsSpec,
			},
			Force: true,
		},
	)

	if errors.Is(f, git.NoErrAlreadyUpToDate) {
		return nil
	}

	return f
}
