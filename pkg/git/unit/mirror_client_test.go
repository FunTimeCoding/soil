package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/git/face"
	"github.com/funtimecoding/soil/pkg/git/mirror"
	"github.com/funtimecoding/soil/pkg/git/mirror/mock_client"
	"os"
	"path/filepath"
	"testing"
)

func TestMirrorAndItsMockShareFace(t *testing.T) {
	faces := []face.MirrorClient{
		mirror.New("", "", constant.MainBranch, t.TempDir()),
		mock_client.New(),
	}
	assert.Count(t, 2, faces)
}

func TestMirrorMockSyncsBranch(t *testing.T) {
	m := mock_client.New()
	assert.String(t, "", m.Revision())
	base := m.Push(map[string]string{"site.yml": "---\n"})
	head := m.Push(map[string]string{"hosts.yml": "---\n"}, base)
	_, e := m.Export(head, t.TempDir())
	assert.True(t, not_found.Is(e))
	assert.FatalOnError(t, m.Sync(t.Context()))
	assert.String(t, head[:constant.HashLength], m.Revision())
	target := t.TempDir()
	revision, f := m.Export(head[:constant.HashLength], target)
	assert.FatalOnError(t, f)
	assert.String(t, head[:constant.HashLength], revision)
	b, g := os.ReadFile(filepath.Join(target, "hosts.yml"))
	assert.FatalOnError(t, g)
	assert.String(t, "---\n", string(b))
}

func TestMirrorMockFetchesOffered(t *testing.T) {
	m := mock_client.New()
	base := m.Push(map[string]string{"site.yml": "---\n"})
	assert.FatalOnError(t, m.Sync(t.Context()))
	offered := m.Offer(map[string]string{"bravo.yml": "---\n"}, base)
	_, e := m.Export(offered, t.TempDir())
	assert.True(t, not_found.Is(e))
	assert.FatalOnError(t, m.Fetch(t.Context()))
	merge, f := m.MergeBase(offered)
	assert.FatalOnError(t, f)
	assert.String(t, base, merge)
	assert.Integer(t, 1, m.Fetches)
}

func TestMirrorMockRefusesUnrelated(t *testing.T) {
	m := mock_client.New()
	m.Push(map[string]string{"site.yml": "---\n"})
	assert.FatalOnError(t, m.Sync(t.Context()))
	unrelated := m.Offer(map[string]string{"other.yml": "---\n"})
	assert.FatalOnError(t, m.Fetch(t.Context()))
	_, e := m.MergeBase(unrelated)
	assert.True(t, conflict.Is(e))
}

func TestMirrorMockFailsAndRefuses(t *testing.T) {
	m := mock_client.New()
	m.Failure = errors.New("unreachable")
	assert.True(t, m.Sync(t.Context()) != nil)
	assert.True(t, m.Fetch(t.Context()) != nil)
	m.Failure = nil
	m.Refusal = conflict.Format(constant.MirrorChangedFormat, "alfa")
	assert.True(t, conflict.Is(m.Sync(t.Context())))
	assert.Integer(t, 2, m.Syncs)
}
