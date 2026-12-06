package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"os"
	"path/filepath"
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
	assert.String(t, "# A\n", repo.Files.ReadString("doc/a.md"))
	assert.True(t, repo.Files.Has("tmp/note.txt"))
	assert.String(t, "", repo.Files.ReadString("tmp/note.txt"))
	assert.Integer(t, 6, int(repo.Files.FileAt("tmp/note.txt").Size))
	assert.Boolean(t, false, repo.Files.Has(".git/HEAD"))
	assert.String(t, "package x\n", repo.Files.ReadString("pkg/x/generated.go"))
	assert.Strings(t, nil, empty)
}

func TestWalkStopsAtNestedModule(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "go.mod", "module alfa\n")
	system_tester.New(t).Write(root, "doc/a.md", "# A\n")
	system_tester.New(t).Write(root, "graft/bravo/go.mod", "module bravo\n")
	system_tester.New(t).Write(root, "graft/bravo/doc/b.md", "# Bravo\n")
	repo, _ := lint.Walk(root, option.New("", false))
	assert.True(t, repo.Files.Has("doc/a.md"))
	assert.Boolean(t, false, repo.Files.Has("graft/bravo/go.mod"))
	assert.Boolean(t, false, repo.Files.Has("graft/bravo/doc/b.md"))
	nested, _ := lint.Walk(
		filepath.Join(root, "graft", "bravo"),
		option.New("", false),
	)
	assert.True(t, nested.Files.Has("doc/b.md"))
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
	_, e := o.Trees.Tree(root).Read("alfa.md")
	assert.FatalOnError(t, e)
	system_tester.New(t).Write(root, "alfa.md", "charlie\n")
	repo, _ := lint.Walk(root, o)
	assert.String(t, "bravo\n", repo.Files.ReadString("alfa.md"))
}

func TestWalkVanishedFileAbsent(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/alfa.md", "# Alfa\n")
	system_tester.New(t).Write(root, "doc/bravo.md", "# Bravo\n")
	o := option.New("", false)
	o.Trees.Tree(root)
	assert.FatalOnError(t, os.Remove(filepath.Join(root, "doc", "bravo.md")))
	repo, _ := lint.Walk(root, o)
	assert.String(t, "# Alfa\n", repo.Files.ReadString("doc/alfa.md"))
	assert.Boolean(t, false, repo.Files.Has("doc/bravo.md"))
}

func TestWalkNestedSkippedTreeKnownNotRead(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "pkg/alfa/tmp/note.txt", "draft\n")
	repo, _ := lint.Walk(root, option.New("", false))
	assert.True(t, repo.Files.Has("pkg/alfa/tmp/note.txt"))
	assert.String(t, "", repo.Files.ReadString("pkg/alfa/tmp/note.txt"))
}

func TestWalkAnchoredSkipOnlyAtRoot(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/alfa.md", "# Alfa\n")
	system_tester.New(t).Write(root, "pkg/doc/bravo.md", "# Bravo\n")
	repo, _ := lint.Walk(root, option.New("/doc", false))
	assert.String(t, "", repo.Files.ReadString("doc/alfa.md"))
	assert.String(t, "# Bravo\n", repo.Files.ReadString("pkg/doc/bravo.md"))
}
