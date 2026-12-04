package mirror

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func (m *Mirror) clone(x context.Context) error {
	if !vacant(m.directory) {
		return conflict.Format(constant.MirrorOccupiedFormat, m.directory)
	}

	_, e := git.PlainCloneContext(
		x,
		m.directory,
		false,
		&git.CloneOptions{
			URL:           m.locator,
			Auth:          m.authentication(),
			RemoteName:    constant.OriginRemote,
			ReferenceName: plumbing.NewBranchReferenceName(m.branch),
			SingleBranch:  true,
		},
	)

	return e
}
