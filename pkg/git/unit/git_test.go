package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/git/remote"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/contains"
	"testing"
)

func TestConstant(t *testing.T) {
	assert.String(t, "v", constant.VersionPrefix)
	assert.String(t, "HEAD", constant.HeadReference)
	assert.Integer(t, 7, constant.HashLength)
}

func TestBranchIsMainOrDetachedHead(t *testing.T) {
	assert.True(
		t,
		contains.Any(
			[]string{git.Branch(git.FindDirectory())},
			[]string{constant.MainBranch, constant.HeadReference},
		),
	)
}

func TestCommitTimesOutsideRepository(t *testing.T) {
	_, e := git.CommitTimes(t.Context(), t.TempDir())
	assert.Error(t, e)
}

func TestCancelledCommitTimesNeverRunsGit(t *testing.T) {
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := git.CommitTimes(x, git.FindDirectory())
	assert.Error(t, e)
}

func TestStatus(t *testing.T) {
	git.Status(git.FindDirectory())
}

func TestTags(t *testing.T) {
	git.Tags(git.FindDirectory())
}

func TestTree(t *testing.T) {
	git.Tree(git.FindDirectory())
}

func TestRemote(t *testing.T) {
	assert.Any(
		t,
		&remote.Remote{Name: "Alfa", Locator: "Bravo", Provider: "Charlie"},
		remote.New(
			stringsConstant.UpperAlfa,
			stringsConstant.UpperBravo,
			stringsConstant.UpperCharlie,
		),
	)
}
