package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWalkSkippedTreeKnownNotRead(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/a.md", "# A\n")
	system_tester.New(t).Write(root, "tmp/note.txt", "draft\n")
	system_tester.New(t).Write(root, ".git/HEAD", "ref: refs/heads/main\n")
	system_tester.New(t).Write(root, "pkg/x/generated.go", "package x\n")
	repo, empty := lint.Walk(root, option.New("", false))
	assert.String(t, root, repo.Root)
	assert.String(t, "# A\n", vfs.ReadString(repo.Files, "doc/a.md"))
	assert.True(t, vfs.Exists(repo.Files, "tmp/note.txt"))
	assert.False(t, slices.Contains(repo.Scope, "tmp/note.txt"))
	assert.True(t, slices.Contains(repo.Scope, "doc/a.md"))
	note, e := fs.Stat(repo.Files, "tmp/note.txt")
	assert.FatalOnError(t, e)
	assert.Integer(t, 6, int(note.Size()))
	assert.Boolean(t, false, vfs.Exists(repo.Files, ".git/HEAD"))
	assert.String(
		t,
		"package x\n",
		vfs.ReadString(repo.Files, "pkg/x/generated.go"),
	)
	assert.Strings(t, nil, empty)
}

func TestWalkStopsAtNestedModule(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "go.mod", "module alfa\n")
	system_tester.New(t).Write(root, "doc/a.md", "# A\n")
	system_tester.New(t).Write(root, "graft/bravo/go.mod", "module bravo\n")
	system_tester.New(t).Write(root, "graft/bravo/doc/b.md", "# Bravo\n")
	repo, _ := lint.Walk(root, option.New("", false))
	assert.True(t, vfs.Exists(repo.Files, "doc/a.md"))
	assert.Boolean(t, false, vfs.Exists(repo.Files, "graft/bravo/go.mod"))
	assert.Boolean(t, false, vfs.Exists(repo.Files, "graft/bravo/doc/b.md"))
	nested, _ := lint.Walk(
		filepath.Join(root, "graft", "bravo"),
		option.New("", false),
	)
	assert.True(t, vfs.Exists(nested.Files, "doc/b.md"))
}

func TestWalkEmptyDirectoriesOutsideSkips(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/a.md", "# A\n")
	system.MakeDirectory(filepath.Join(root, "doc", "empty"))
	system.MakeDirectory(filepath.Join(root, "tmp", "empty"))
	system.MakeDirectory(filepath.Join(root, ".git", "empty"))
	_, empty := lint.Walk(root, option.New("", false))
	assert.Strings(t, []string{"doc/empty"}, empty)
}

func TestWalkDirectoryHoldingOnlyLinkIsNotEmpty(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/a.md", "# A\n")
	system.MakeDirectory(filepath.Join(root, "linked"))
	assert.FatalOnError(
		t,
		os.Symlink(
			filepath.Join(root, "doc", "a.md"),
			filepath.Join(root, "linked", "a.md"),
		),
	)
	_, empty := lint.Walk(root, option.New("", false))
	assert.Strings(t, nil, empty)
}

func TestWalkLinkToEmptyDirectoryIsNotEmpty(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/a.md", "# A\n")
	system.MakeDirectory(filepath.Join(root, "doc", "empty"))
	assert.FatalOnError(
		t,
		os.Symlink(
			filepath.Join(root, "doc", "empty"),
			filepath.Join(root, "linked"),
		),
	)
	_, empty := lint.Walk(root, option.New("", false))
	assert.Strings(t, []string{"doc/empty"}, empty)
}

func TestWalkReadsForestTreeNotDisk(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.md", "bravo\n")
	o := option.New("", false)
	_, e := o.Trees.Tree(root).ReadFile("alfa.md")
	assert.FatalOnError(t, e)
	system_tester.New(t).Write(root, "alfa.md", "charlie\n")
	repo, _ := lint.Walk(root, o)
	assert.String(t, "bravo\n", vfs.ReadString(repo.Files, "alfa.md"))
}

func TestWalkVanishedFileListedUntilRead(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/alfa.md", "# Alfa\n")
	system_tester.New(t).Write(root, "doc/bravo.md", "# Bravo\n")
	o := option.New("", false)
	o.Trees.Tree(root)
	assert.FatalOnError(t, os.Remove(filepath.Join(root, "doc", "bravo.md")))
	repo, _ := lint.Walk(root, o)
	assert.String(t, "# Alfa\n", vfs.ReadString(repo.Files, "doc/alfa.md"))
	assert.True(t, vfs.Exists(repo.Files, "doc/bravo.md"))
	_, e := fs.ReadFile(repo.Files, "doc/bravo.md")
	assert.True(t, errors.Is(e, fs.ErrNotExist))
	assert.Boolean(t, false, vfs.Exists(repo.Files, "doc/bravo.md"))
}

func TestWalkNestedSkippedTreeKnownNotRead(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "pkg/alfa/tmp/note.txt", "draft\n")
	repo, _ := lint.Walk(root, option.New("", false))
	assert.True(t, vfs.Exists(repo.Files, "pkg/alfa/tmp/note.txt"))
	assert.False(t, slices.Contains(repo.Scope, "pkg/alfa/tmp/note.txt"))
}

func TestWalkAnchoredSkipOnlyAtRoot(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/alfa.md", "# Alfa\n")
	system_tester.New(t).Write(root, "pkg/doc/bravo.md", "# Bravo\n")
	repo, _ := lint.Walk(root, option.New("/doc", false))
	assert.False(t, slices.Contains(repo.Scope, "doc/alfa.md"))
	assert.True(t, slices.Contains(repo.Scope, "pkg/doc/bravo.md"))
}

func TestWalkLiteralSearchKeepsToScope(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(
		root,
		"tmp/note.go",
		"package note\n\nconst Image = \"ghcr.io/bravo/charlie\"\n",
	)
	repo, _ := lint.Walk(root, option.New("", false))
	assert.False(t, repo.Literal("", "ghcr.io/bravo/charlie"))
	system_tester.New(t).Write(
		root,
		"pkg/delta/delta.go",
		"package delta\n\nconst Image = \"ghcr.io/bravo/charlie\"\n",
	)
	scoped, _ := lint.Walk(root, option.New("", false))
	assert.True(t, scoped.Literal("", "ghcr.io/bravo/charlie"))
}
