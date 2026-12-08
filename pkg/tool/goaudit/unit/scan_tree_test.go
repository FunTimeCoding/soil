package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"github.com/funtimecoding/soil/pkg/vfs"
	"github.com/funtimecoding/soil/pkg/vfs/warm_tree"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestTreeSkipsUnderscoreDirectories(t *testing.T) {
	base := t.TempDir()
	scan_tester.WriteSource(base, "pkg/alfa/alfa_test.go")
	scan_tester.WriteSource(base, "scratch/_bravo/bravo/bravo_test.go")
	scan_tester.WriteSource(base, "pkg/charlie/_probe/charlie_test.go")
	v := scan.Tree(warm_tree.New(base))
	assert.Integer(t, 1, len(vfs.Files(v)))
	result := scan.MisplacedTests(v)
	assert.Integer(t, 1, len(result))
	assert.String(t, "pkg/alfa/alfa_test.go", result[0].Path)
}

func TestTreeSkipsTemporaryDirectories(t *testing.T) {
	base := t.TempDir()
	scan_tester.WriteSource(base, "pkg/alfa/alfa_test.go")
	scan_tester.WriteSource(base, "tmp/bravo/bravo_test.go")
	scan_tester.WriteSource(base, "pkg/charlie/tmp/charlie_test.go")
	assert.Strings(
		t,
		[]string{"pkg/alfa/alfa_test.go"},
		vfs.Files(scan.Tree(warm_tree.New(base))),
	)
}

func TestTreeStopsAtNestedModule(t *testing.T) {
	base := t.TempDir()
	scan_tester.WriteSource(base, "pkg/alfa/alfa_test.go")
	system_tester.New(t).Write(base, "graft/bravo/go.mod", "module bravo\n")
	scan_tester.WriteSource(base, "graft/bravo/bravo_test.go")
	assert.Strings(
		t,
		[]string{"pkg/alfa/alfa_test.go"},
		vfs.Files(scan.Tree(warm_tree.New(base))),
	)
}

func TestTreeSkipsLinkedDirectories(t *testing.T) {
	base := t.TempDir()
	scan_tester.WriteSource(base, "pkg/alfa/alfa_test.go")
	assert.FatalOnError(
		t,
		os.Symlink(
			filepath.Join(base, constant.PackageDirectory),
			filepath.Join(base, "linked"),
		),
	)
	assert.Strings(
		t,
		[]string{"pkg/alfa/alfa_test.go"},
		vfs.Files(scan.Tree(warm_tree.New(base))),
	)
}

func TestTreeVanishedFileListedUntilRead(t *testing.T) {
	base := t.TempDir()
	scan_tester.WriteSource(base, "pkg/alfa/alfa_test.go")
	scan_tester.WriteSource(base, "pkg/bravo/bravo_test.go")
	tree := warm_tree.New(base)
	assert.FatalOnError(
		t,
		os.Remove(
			filepath.Join(base, filepath.FromSlash("pkg/bravo/bravo_test.go")),
		),
	)
	v := scan.Tree(tree)
	assert.Strings(
		t,
		[]string{"pkg/alfa/alfa_test.go", "pkg/bravo/bravo_test.go"},
		vfs.Files(v),
	)
	_, e := fs.ReadFile(v, "pkg/bravo/bravo_test.go")
	assert.True(t, errors.Is(e, fs.ErrNotExist))
	assert.Strings(t, []string{"pkg/alfa/alfa_test.go"}, vfs.Files(v))
}

func TestTreeSkipsGoExcludedDirectories(t *testing.T) {
	base := t.TempDir()
	scan_tester.WriteSource(base, "pkg/alfa/alfa_test.go")
	scan_tester.WriteSource(base, "vendor/bravo/bravo.go")
	scan_tester.WriteSource(base, "pkg/charlie/testdata/charlie_test.go")
	scan_tester.WriteSource(base, ".github/delta/delta.go")
	assert.Strings(
		t,
		[]string{"pkg/alfa/alfa_test.go"},
		vfs.Files(scan.Tree(warm_tree.New(base))),
	)
}
