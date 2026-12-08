package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"github.com/funtimecoding/soil/pkg/vfs/types/layer_tree"
	"github.com/funtimecoding/soil/pkg/vfs/unit/layer_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestLayerTreeSpeaksFileSystem(t *testing.T) {
	root := layer_tester.New(t).Module()
	base := layer.New(warm_forest.New(), root)
	base.Write(filepath.Join(root, "golf/hotel.go"), []byte("package golf\n"))
	base.Remove(filepath.Join(root, "alfa/bravo.go"))
	base.Move(
		filepath.Join(root, "charlie/charlie.go"),
		filepath.Join(root, "india/charlie.go"),
	)
	base.MoveDirectory(
		filepath.Join(root, "delta"),
		filepath.Join(root, "juliet"),
	)
	top := layer.Over(base)
	top.Write(filepath.Join(root, "kilo.go"), []byte("package example\n"))
	tree := layer_tree.New(top, root)
	assert.FatalOnError(
		t,
		fstest.TestFS(
			tree,
			"alfa/alfa.go",
			"golf/hotel.go",
			"india/charlie.go",
			"juliet/delta.go",
			"kilo.go",
		),
	)

	for _, gone := range []string{"alfa/bravo.go", "charlie/charlie.go", "delta"} {
		_, e := tree.Stat(gone)
		assert.True(t, errors.Is(e, fs.ErrNotExist))
	}

	charlie, e := tree.ReadDir("charlie")
	assert.FatalOnError(t, e)
	assert.Count(t, 0, charlie)
}

func TestLayerTreeBringsBackMovedDirectoryWrittenInto(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	l.MoveDirectory(filepath.Join(root, "delta"), filepath.Join(root, "juliet"))
	l.Write(filepath.Join(root, "delta/new.go"), []byte("package delta\n"))
	tree := layer_tree.New(l, root)
	stat, e := tree.Stat("delta")
	assert.FatalOnError(t, e)
	assert.True(t, stat.IsDir())
	entries, f := tree.ReadDir("delta")
	assert.FatalOnError(t, f)
	assert.Count(t, 1, entries)
}

func TestLayerTreeKeepsEmptyDirectoryOnDisk(t *testing.T) {
	root := layer_tester.New(t).Module()
	system.MakeDirectory(filepath.Join(root, "lima"))
	tree := layer_tree.New(layer.New(warm_forest.New(), root), root)
	stat, e := tree.Stat("lima")
	assert.FatalOnError(t, e)
	assert.True(t, stat.IsDir())
}

func TestLayerTreeFindsRootOfPath(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	tree, relative, found := layer_tree.Find(
		l,
		filepath.Join(root, "alfa/alfa.go"),
	)
	assert.True(t, found)
	assert.String(t, "alfa/alfa.go", relative)
	_, e := tree.Stat(relative)
	assert.FatalOnError(t, e)
	_, _, outside := layer_tree.Find(l, t.TempDir())
	assert.False(t, outside)
}
