package origin_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"testing"
)

func New(t *testing.T) *Origin {
	t.Helper()
	directory := t.TempDir()
	r, e := git.PlainInitWithOptions(
		directory,
		&git.PlainInitOptions{
			InitOptions: git.InitOptions{DefaultBranch: plumbing.Main},
		},
	)
	assert.FatalOnError(t, e)
	result := &Origin{Directory: directory, repository: r, t: t}
	result.Commit("site.yml", "---\n")

	return result
}
