package origin_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func (o *Origin) Branch(name string) {
	o.t.Helper()
	w, e := o.repository.Worktree()
	assert.FatalOnError(o.t, e)
	assert.FatalOnError(
		o.t,
		w.Checkout(
			&git.CheckoutOptions{
				Branch: plumbing.NewBranchReferenceName(name),
				Create: true,
			},
		),
	)
}
