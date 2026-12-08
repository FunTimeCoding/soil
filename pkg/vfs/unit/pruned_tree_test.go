package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"github.com/funtimecoding/soil/pkg/vfs/types/layer_tree"
	"github.com/funtimecoding/soil/pkg/vfs/types/pruned_tree"
	"github.com/funtimecoding/soil/pkg/vfs/unit/layer_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"io/fs"
	"path"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestPrunedTreeSpeaksFileSystem(t *testing.T) {
	base := fstest.MapFS{
		"alfa/bravo.go":          {Data: []byte("package alfa\n")},
		"alfa/nested/go.mod":     {Data: []byte("module nested\n")},
		"alfa/nested/charlie.go": {Data: []byte("package nested\n")},
		"tmp/delta.go":           {Data: []byte("package tmp\n")},
		"echo.md":                {Data: []byte("echo\n")},
	}
	tree := pruned_tree.New(
		base,
		func(directory string) bool {
			if path.Base(directory) == "tmp" {
				return true
			}

			_, e := fs.Stat(base, path.Join(directory, "go.mod"))

			return e == nil
		},
	)
	assert.FatalOnError(t, fstest.TestFS(tree, "alfa/bravo.go", "echo.md"))

	for _, hidden := range []string{"tmp", "tmp/delta.go", "alfa/nested", "alfa/nested/charlie.go"} {
		_, e := tree.Stat(hidden)
		assert.True(t, errors.Is(e, fs.ErrNotExist))
	}

	root, e := tree.ReadDir(soil.CurrentDirectory)
	assert.FatalOnError(t, e)
	var names []string

	for _, entry := range root {
		names = append(names, entry.Name())
	}

	assert.Strings(t, []string{"alfa", "echo.md"}, names)
}

func TestPrunedTreeStacksOverLayerTree(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	l.Write(filepath.Join(root, "tmp/foxtrot.go"), []byte("package tmp\n"))
	l.Write(filepath.Join(root, "golf/hotel.go"), []byte("package golf\n"))
	tree := pruned_tree.New(
		layer_tree.New(l, root),
		func(directory string) bool {
			return directory == "tmp"
		},
	)
	_, e := tree.Stat("golf/hotel.go")
	assert.FatalOnError(t, e)
	_, f := tree.Stat("tmp/foxtrot.go")
	assert.True(t, errors.Is(f, fs.ErrNotExist))
}
