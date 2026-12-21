package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/git/mirror"
	"github.com/funtimecoding/soil/pkg/git/origin_tester"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMirrorExportsCommitFiles(t *testing.T) {
	o := origin_tester.New(t)
	commit := o.Commit("roles/alfa/tasks/main.yml", "---\n")
	m := mirror.New(
		o.Directory,
		"",
		constant.MainBranch,
		filepath.Join(t.TempDir(), "checkout"),
	)
	assert.NoError(t, m.Sync(t.Context()))
	target := t.TempDir()
	revision, e := m.Export(commit, target)
	assert.NoError(t, e)
	assert.String(t, commit, revision)
	b, f := os.ReadFile(filepath.Join(target, "roles/alfa/tasks/main.yml"))
	assert.NoError(t, f)
	assert.String(t, "---\n", string(b))
	_, g := m.Export("0123456", target)
	assert.True(t, not_found.Is(g))
}

func TestMirrorFetchesOtherBranches(t *testing.T) {
	o := origin_tester.New(t)
	m := mirror.New(
		o.Directory,
		"",
		constant.MainBranch,
		filepath.Join(t.TempDir(), "checkout"),
	)
	assert.NoError(t, m.Sync(t.Context()))
	o.Branch("bravo")
	commit := o.Commit("bravo.yml", "---\n")
	_, e := m.Export(commit, t.TempDir())
	assert.True(t, not_found.Is(e))
	assert.NoError(t, m.Fetch(t.Context()))
	_, f := m.Export(commit, t.TempDir())
	assert.NoError(t, f)
}

func TestMirrorMergeBaseOfBranch(t *testing.T) {
	o := origin_tester.New(t)
	fork := o.Head()
	o.Branch("bravo")
	commit := o.Commit("bravo.yml", "---\n")
	o.Switch(constant.MainBranch)
	o.Commit("charlie.yml", "---\n")
	m := mirror.New(
		o.Directory,
		"",
		constant.MainBranch,
		filepath.Join(t.TempDir(), "checkout"),
	)
	assert.NoError(t, m.Sync(t.Context()))
	assert.NoError(t, m.Fetch(t.Context()))
	base, e := m.MergeBase(commit)
	assert.NoError(t, e)
	assert.True(t, strings.HasPrefix(base, fork))
	_, f := m.MergeBase("0123456")
	assert.True(t, not_found.Is(f))
}

func TestMirrorRevisionOutsideCheckout(t *testing.T) {
	m := mirror.New("", "", constant.MainBranch, t.TempDir())
	assert.String(t, "", m.Revision())
}
