package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"github.com/funtimecoding/soil/pkg/vfs/unit/layer_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLayerRenameReadsSourceBeforeCommit(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.jpg", "bravo")
	alfa := filepath.Join(root, "alfa.jpg")
	earlier := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	assert.FatalOnError(t, os.Chtimes(alfa, earlier, earlier))
	l := layer.New(warm_forest.New(), root)
	charlie := filepath.Join(root, "2020", "01", "alfa.jpg")
	l.Move(alfa, charlie)
	assert.String(t, "bravo", layer_tester.New(t).Content(l, charlie))
	stat, e := l.Stat(charlie)
	assert.FatalOnError(t, e)
	assert.True(t, stat.ModTime().Equal(earlier))
	assert.False(t, l.Exists(alfa))
	assert.False(t, system.FileExists(charlie))
}

func TestLayerCommitRenameKeepsModificationTime(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.jpg", "bravo")
	alfa := filepath.Join(root, "alfa.jpg")
	earlier := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	assert.FatalOnError(t, os.Chtimes(alfa, earlier, earlier))
	l := layer.New(warm_forest.New(), root)
	charlie := filepath.Join(root, "2020", "01", "alfa.jpg")
	l.Move(alfa, charlie)
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Count(t, 0, refused)
	assert.False(t, system.FileExists(alfa))
	stat, f := os.Stat(charlie)
	assert.FatalOnError(t, f)
	assert.True(t, stat.ModTime().Equal(earlier))
}

func TestLayerRenameChainCollapses(t *testing.T) {
	root := layer_tester.New(t).Module()
	bravo := filepath.Join(root, "alfa/bravo.go")
	delta := filepath.Join(root, "alfa/delta.go")
	echo := filepath.Join(root, "alfa/echo.go")
	l := layer.New(warm_forest.New(), root)
	l.Move(bravo, delta)
	l.Move(delta, echo)
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Count(t, 0, refused)
	assert.False(t, system.FileExists(bravo))
	assert.False(t, system.FileExists(delta))
	assert.String(
		t,
		"package alfa\n\nfunc Bravo() {}\n",
		testutil.ReadFile(t, echo),
	)
}

func TestLayerMoveOfWrittenFileMovesContent(t *testing.T) {
	root := layer_tester.New(t).Module()
	written := filepath.Join(root, "alfa/hotel.go")
	moved := filepath.Join(root, "alfa/india.go")
	l := layer.New(warm_forest.New(), root)
	l.Write(written, []byte("package alfa\n"))
	l.Move(written, moved)
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Count(t, 0, refused)
	assert.False(t, system.FileExists(written))
	assert.String(t, "package alfa\n", testutil.ReadFile(t, moved))
}

func TestLayerRenameThenRewriteEndsWithNewContent(t *testing.T) {
	root := layer_tester.New(t).Module()
	bravo := filepath.Join(root, "alfa/bravo.go")
	juliet := filepath.Join(root, "juliet/bravo.go")
	l := layer.New(warm_forest.New(), root)
	l.Move(bravo, juliet)
	l.Write(juliet, []byte("package juliet\n"))
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Count(t, 0, refused)
	assert.False(t, system.FileExists(bravo))
	assert.String(t, "package juliet\n", testutil.ReadFile(t, juliet))
}

func TestLayerOverlayListsRenamedTarget(t *testing.T) {
	root := layer_tester.New(t).Module()
	bravo := filepath.Join(root, "alfa/bravo.go")
	foxtrot := filepath.Join(root, "alfa/foxtrot.go")
	l := layer.New(warm_forest.New(), root)
	l.Move(bravo, foxtrot)
	overlay := l.Overlay()
	assert.String(
		t,
		"package alfa\n\nfunc Bravo() {}\n",
		string(overlay[foxtrot]),
	)
	assert.String(
		t,
		"//go:build ignore\n\npackage alfa\n",
		string(overlay[bravo]),
	)
}

func TestLayerExistsStatsWithoutReading(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.jpg", "bravo")
	alfa := filepath.Join(root, "alfa.jpg")
	l := layer.New(warm_forest.New(), root)
	assert.FatalOnError(t, os.Chmod(alfa, 0))
	assert.True(t, l.Exists(alfa))
}

func TestLayerCommitReplacesFileWhole(t *testing.T) {
	root := layer_tester.New(t).Module()
	bravo := filepath.Join(root, "alfa/bravo.go")
	assert.FatalOnError(t, os.Chmod(bravo, 0755))
	before, e := os.Stat(bravo)
	assert.FatalOnError(t, e)
	l := layer.New(warm_forest.New(), root)
	l.Write(bravo, []byte("package alfa\n\nfunc Bravo() int { return 1 }\n"))
	refused, f := l.Commit()
	assert.FatalOnError(t, f)
	assert.Count(t, 0, refused)
	after, g := os.Stat(bravo)
	assert.FatalOnError(t, g)
	assert.False(t, os.SameFile(before, after))
	assert.True(t, after.Mode().Perm() == 0755)
	entries, h := os.ReadDir(filepath.Dir(bravo))
	assert.FatalOnError(t, h)
	assert.Count(t, 2, entries)
}
