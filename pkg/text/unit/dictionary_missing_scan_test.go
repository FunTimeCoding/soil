package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/warm_tree"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/text/dictionary"
	"github.com/funtimecoding/soil/pkg/text/dictionary/check/missing"
	"os"
	"path/filepath"
	"testing"
)

func TestMissingScanPolicy(t *testing.T) {
	root := t.TempDir()
	files := system_tester.New(t)
	files.Write(root, ".gitignore", ".envrc\n")
	files.Write(root, "doc/alfa.md", "alfa\n")
	files.Write(root, ".envrc", "export BRAVO=1\n")
	files.Write(root, "tmp/charlie.md", "charlie\n")
	files.Write(root, "doc/delta.md", "delta\n")
	tree := warm_tree.New(root)
	assert.FatalOnError(t, os.Remove(filepath.Join(root, "doc", "delta.md")))
	usage := map[string]*dictionary.WordUsage{
		"alfa":    dictionary.NewWordUsage("alfa", "Test", false),
		"bravo":   dictionary.NewWordUsage("bravo", "Test", false),
		"charlie": dictionary.NewWordUsage("charlie", "Test", false),
		"delta":   dictionary.NewWordUsage("delta", "Test", false),
	}
	assert.Integer(t, 3, missing.Scan(tree, usage))
	assert.True(t, usage["alfa"].Used)
	assert.True(t, usage["bravo"].Used)
	assert.False(t, usage["charlie"].Used)
	assert.False(t, usage["delta"].Used)
}
