package origin_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"time"
)

func (o *Origin) commitAll(message string) string {
	o.t.Helper()
	w, e := o.repository.Worktree()
	assert.NoError(o.t, e)
	assert.NoError(o.t, w.AddWithOptions(&git.AddOptions{All: true}))
	hash, f := w.Commit(
		message,
		&git.CommitOptions{
			Author: &object.Signature{
				Name:  "alfa",
				Email: "alfa@example.com",
				When:  time.Now(),
			},
		},
	)
	assert.NoError(o.t, f)

	return hash.String()[:constant.HashLength]
}
