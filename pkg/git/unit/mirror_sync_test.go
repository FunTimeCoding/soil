package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/git/mirror"
	"github.com/funtimecoding/soil/pkg/git/origin_tester"
	"os"
	"path/filepath"
	"testing"
)

func TestMirrorClonesAndFollows(t *testing.T) {
	o := origin_tester.New(t)
	directory := filepath.Join(t.TempDir(), "checkout")
	m := mirror.New(o.Directory, "", constant.MainBranch, directory)
	assert.FatalOnError(t, m.Sync(t.Context()))
	second := o.Commit("hosts.yml", "---\n")
	assert.FatalOnError(t, m.Sync(t.Context()))
	assert.String(t, second, m.Revision())
	_, e := os.Stat(filepath.Join(directory, "hosts.yml"))
	assert.FatalOnError(t, e)
}

func TestMirrorKeepsLocalChanges(t *testing.T) {
	o := origin_tester.New(t)
	directory := filepath.Join(t.TempDir(), "checkout")
	m := mirror.New(o.Directory, "", constant.MainBranch, directory)
	assert.FatalOnError(t, m.Sync(t.Context()))
	changed := filepath.Join(directory, "site.yml")
	assert.FatalOnError(t, os.WriteFile(changed, []byte("edited\n"), 0o600))
	o.Commit("hosts.yml", "---\n")
	assert.True(t, conflict.Is(m.Sync(t.Context())))
	b, e := os.ReadFile(changed)
	assert.FatalOnError(t, e)
	assert.String(t, "edited\n", string(b))
}

func TestMirrorRefusesOccupiedDirectory(t *testing.T) {
	o := origin_tester.New(t)
	directory := t.TempDir()
	assert.FatalOnError(
		t,
		os.WriteFile(filepath.Join(directory, "notes"), nil, 0o600),
	)
	m := mirror.New(o.Directory, "", constant.MainBranch, directory)
	assert.True(t, conflict.Is(m.Sync(t.Context())))
}

func TestMirrorRefusesForeignClone(t *testing.T) {
	o := origin_tester.New(t)
	directory := filepath.Join(t.TempDir(), "checkout")
	assert.FatalOnError(
		t,
		mirror.New(
			o.Directory,
			"",
			constant.MainBranch,
			directory,
		).Sync(t.Context()),
	)
	other := origin_tester.New(t)
	assert.True(
		t,
		conflict.Is(
			mirror.New(
				other.Directory,
				"",
				constant.MainBranch,
				directory,
			).Sync(t.Context()),
		),
	)
}

func TestMirrorFailsOnUnreachableRemote(t *testing.T) {
	o := origin_tester.New(t)
	directory := filepath.Join(t.TempDir(), "checkout")
	m := mirror.New(o.Directory, "", constant.MainBranch, directory)
	assert.FatalOnError(t, m.Sync(t.Context()))
	before := m.Revision()
	assert.FatalOnError(t, os.RemoveAll(o.Directory))
	assert.True(t, m.Sync(t.Context()) != nil)
	assert.True(t, m.Fetch(t.Context()) != nil)
	assert.String(t, before, m.Revision())
}

func TestMirrorWithoutLocatorReadsDirectory(t *testing.T) {
	directory := t.TempDir()
	m := mirror.New("", "", constant.MainBranch, directory)
	assert.FatalOnError(t, m.Sync(t.Context()))
	assert.FatalOnError(t, m.Fetch(t.Context()))
	assert.String(t, "", m.Revision())
}
