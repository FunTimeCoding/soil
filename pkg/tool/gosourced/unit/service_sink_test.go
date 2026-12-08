package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/sink"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"github.com/funtimecoding/soil/pkg/vfs/unit/layer_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"os"
	"path/filepath"
	"testing"
)

func TestSinkWritesIntoItsLayerOnly(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.go")
	l := layer.New(warm_forest.New(), root)
	s := sink.New(root, l)
	assert.True(t, s.Empty())
	s.Write(path, []byte("first"))
	s.Write(path, []byte("second"))
	assert.False(t, s.Empty())
	assert.False(t, system.FileExists(path))
	assert.String(t, "second", layer_tester.New(t).Content(l, path))
}

func TestSinkDropsOperationsOutsideRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "user")
	assert.FatalOnError(t, os.MkdirAll(root, 0755))
	inside := filepath.Join(root, "a.go")
	assert.FatalOnError(t, os.WriteFile(inside, []byte("user"), 0644))
	outside := filepath.Join(base, "library", "a.go")
	sibling := filepath.Join(base, "user-other", "a.go")
	l := layer.New(warm_forest.New(), root)
	s := sink.New(root, l)
	s.Write(outside, []byte("library"))
	s.Write(sibling, []byte("sibling"))
	s.Rename(inside, outside)
	s.Remove(sibling)
	assert.True(t, s.Empty())
	assert.Strings(t, []string{outside, sibling, outside, sibling}, s.Dropped())
	assert.False(t, l.Exists(outside))
	assert.True(t, l.Exists(inside))
}

func TestSinkMovesFilesAndDirectories(t *testing.T) {
	root := t.TempDir()
	removed := filepath.Join(root, "b.go")
	assert.FatalOnError(t, os.WriteFile(removed, []byte("b"), 0644))
	assert.FatalOnError(t, os.MkdirAll(filepath.Join(root, "alfa"), 0755))
	assert.FatalOnError(
		t,
		os.WriteFile(filepath.Join(root, "alfa", "c.go"), []byte("c"), 0644),
	)
	written := filepath.Join(root, "a.go")
	moved := filepath.Join(root, "target", "a.go")
	l := layer.New(warm_forest.New(), root)
	s := sink.New(root, l)
	s.Write(written, []byte("a"))
	s.Rename(written, moved)
	s.Remove(removed)
	s.Rename(filepath.Join(root, "alfa"), filepath.Join(root, "bravo"))
	assert.String(t, "a", layer_tester.New(t).Content(l, moved))
	assert.String(
		t,
		"c",
		layer_tester.New(t).Content(l, filepath.Join(root, "bravo", "c.go")),
	)
	assert.False(t, l.Exists(written))
	assert.False(t, l.Exists(removed))
	assert.False(t, l.Exists(filepath.Join(root, "alfa", "c.go")))
	assert.Count(t, 2, s.Renames())
}

func TestSinkRewriteFollowsMoveAndKeepsGuard(t *testing.T) {
	root := t.TempDir()
	assert.FatalOnError(t, os.MkdirAll(filepath.Join(root, "alfa"), 0755))
	document := filepath.Join(root, "alfa", "doc.md")
	assert.FatalOnError(t, os.WriteFile(document, []byte("doc"), 0644))
	l := layer.New(warm_forest.New(), root)
	s := sink.New(root, l)
	s.Rename(filepath.Join(root, "alfa"), filepath.Join(root, "bravo"))
	s.Rewrite(document, []byte("doc"), []byte("document"))
	moved := filepath.Join(root, "bravo", "doc.md")
	assert.String(t, "document", layer_tester.New(t).Content(l, moved))
	assert.False(t, l.Exists(document))
	assert.FatalOnError(t, os.WriteFile(document, []byte("edited"), 0644))
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{document}, refused)
}
