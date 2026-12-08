package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"github.com/funtimecoding/soil/pkg/vfs/warm_tree"
	"github.com/go-git/go-billy/v5/osfs"
	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestWarmTreeHoldsEntriesButGit(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.txt", "bravo\n")
	system_tester.New(t).Write(root, "charlie/delta.go", "package charlie\n")
	system_tester.New(t).Write(root, ".git/config", "echo\n")
	system.MakeDirectory(filepath.Join(root, "empty"))
	assert.FatalOnError(
		t,
		os.Symlink(
			filepath.Join(root, "charlie"),
			filepath.Join(root, "linked"),
		),
	)
	assert.FatalOnError(
		t,
		os.Symlink(
			filepath.Join(root, "alfa.txt"),
			filepath.Join(root, "file"),
		),
	)
	tree := warm_tree.New(root)
	assert.Strings(t, []string{"alfa.txt", "charlie/delta.go"}, tree.Files())
	assert.Strings(
		t,
		[]string{"alfa.txt", "charlie", "empty", "linked"},
		tree.Children(soil.CurrentDirectory),
	)
	empty, _ := tree.Entry("empty")
	assert.True(t, empty.Directory)
	linked, _ := tree.Entry("linked")
	assert.True(t, linked.Directory)
	_, found := tree.Entry(".git/config")
	assert.False(t, found)
}

func TestWarmTreeReadsOnceThenFromMemory(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.txt", "bravo\n")
	tree := warm_tree.New(root)
	first, e := tree.ReadFile("alfa.txt")
	assert.FatalOnError(t, e)
	assert.FatalOnError(t, os.Remove(filepath.Join(root, "alfa.txt")))
	second, f := tree.ReadFile("alfa.txt")
	assert.FatalOnError(t, f)
	assert.String(t, "bravo\n", string(first))
	assert.String(t, "bravo\n", string(second))
}

func TestWarmTreeRefreshNamesWhatChanged(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.txt", "bravo\n")
	system_tester.New(t).Write(root, "charlie/delta.go", "package charlie\n")
	system_tester.New(t).Write(root, "echo/foxtrot.go", "package echo\n")
	tree := warm_tree.New(root)
	_, e := tree.ReadFile("alfa.txt")
	assert.FatalOnError(t, e)
	system_tester.New(t).Write(root, "alfa.txt", "golf hotel\n")
	system_tester.New(t).Write(root, "charlie/india.go", "package charlie\n")
	assert.FatalOnError(t, os.Remove(filepath.Join(root, "echo/foxtrot.go")))
	changed := tree.Refresh()
	assert.Strings(
		t,
		[]string{
			"alfa.txt",
			"charlie",
			"charlie/india.go",
			"echo",
			"echo/foxtrot.go",
		},
		changed,
	)
	b, f := tree.ReadFile("alfa.txt")
	assert.FatalOnError(t, f)
	assert.String(t, "golf hotel\n", string(b))
	assert.Strings(t, nil, tree.Refresh())
}

func TestWarmTreeReadOfMovedFileInstallsItsVersion(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.txt", "bravo\n")
	var observed []string
	tree := warm_tree.NewWithObserver(
		root,
		func(relative string) {
			observed = append(observed, relative)
		},
	)
	system_tester.New(t).Write(root, "alfa.txt", "charlie delta\n")
	b, e := tree.ReadFile("alfa.txt")
	assert.FatalOnError(t, e)
	assert.String(t, "charlie delta\n", string(b))
	stat, f := tree.Stat("alfa.txt")
	assert.FatalOnError(t, f)
	assert.Integer(t, int64(len("charlie delta\n")), stat.Size())
	assert.Strings(t, []string{"alfa.txt"}, observed)
	assert.Strings(t, nil, tree.Refresh())
}

func TestWarmTreeReadOfUnmovedFileReportsNothing(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.txt", "bravo\n")
	var observed []string
	tree := warm_tree.NewWithObserver(
		root,
		func(relative string) {
			observed = append(observed, relative)
		},
	)
	_, e := tree.ReadFile("alfa.txt")
	assert.FatalOnError(t, e)
	assert.Strings(t, nil, observed)
}

func TestWarmTreeReadOfGoneFileDropsIt(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa/bravo.txt", "charlie\n")
	system_tester.New(t).Write(root, "alfa/delta.txt", "echo\n")
	var observed []string
	tree := warm_tree.NewWithObserver(
		root,
		func(relative string) {
			observed = append(observed, relative)
		},
	)
	assert.FatalOnError(t, os.Remove(filepath.Join(root, "alfa", "bravo.txt")))
	_, e := tree.Stat("alfa/bravo.txt")
	assert.FatalOnError(t, e)
	_, f := tree.ReadFile("alfa/bravo.txt")
	assert.True(t, errors.Is(f, fs.ErrNotExist))
	_, g := tree.Stat("alfa/bravo.txt")
	assert.True(t, errors.Is(g, fs.ErrNotExist))
	assert.Strings(t, []string{"delta.txt"}, tree.Children("alfa"))
	assert.Strings(t, []string{"alfa/bravo.txt"}, observed)
	assert.Strings(t, []string{"alfa"}, tree.Refresh())
}

func TestWarmTreeWalkKeepsItsListingWhileReadDrops(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa/bravo.txt", "charlie\n")
	system_tester.New(t).Write(root, "alfa/delta.txt", "echo\n")
	system_tester.New(t).Write(root, "alfa/foxtrot.txt", "golf\n")
	tree := warm_tree.New(root)
	assert.FatalOnError(t, os.Remove(filepath.Join(root, "alfa", "delta.txt")))
	var visited []string
	tree.Visit(
		func(
			string,
			*tree_entry.Entry,
		) bool {
			return true
		},
		func(
			relative string,
			_ *tree_entry.Entry,
		) {
			visited = append(visited, relative)
			tree.Content(relative)
		},
	)
	assert.Strings(
		t,
		[]string{"alfa/bravo.txt", "alfa/delta.txt", "alfa/foxtrot.txt"},
		visited,
	)
	assert.Strings(
		t,
		[]string{"bravo.txt", "foxtrot.txt"},
		tree.Children("alfa"),
	)
}

func TestWarmTreeIgnoreMatcherAnchoredAndDirectory(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, ".gitignore", "/.claude/notes\ntmp/\n")
	ignored := warm_tree.New(root).IgnoreMatcher()
	assert.True(t, ignored(".claude/notes"))
	assert.True(t, ignored(".claude/notes/alfa.md"))
	assert.True(t, ignored("tmp/report.json"))
	assert.Boolean(t, false, ignored(".claude/skills/bravo/SKILL.md"))
	assert.Boolean(t, false, ignored("doc/charlie.md"))
}

func TestWarmTreeIgnoreMatcherWithoutRules(t *testing.T) {
	ignored := warm_tree.New(t.TempDir()).IgnoreMatcher()
	assert.Boolean(t, false, ignored("doc/charlie.md"))
}

func TestWarmTreeIgnoreMatcherAgreesWithGit(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, ".gitignore", "build/\n*.log\n!keep.log\n")
	system_tester.New(t).Write(root, ".git/info/exclude", "local/\n")
	system_tester.New(t).Write(root, "build/.gitignore", "!inside.txt\n")
	system_tester.New(t).Write(root, "build/inside.txt", "alfa\n")
	system_tester.New(t).Write(root, "local/.gitignore", "!secret.txt\n")
	system_tester.New(t).Write(root, "local/secret.txt", "bravo\n")
	system_tester.New(t).Write(root, "doc/.gitignore", "draft.md\n")
	system_tester.New(t).Write(root, "doc/draft.md", "charlie\n")
	system_tester.New(t).Write(root, "doc/final.md", "delta\n")
	system_tester.New(t).Write(root, "alfa.log", "echo\n")
	system_tester.New(t).Write(root, "keep.log", "foxtrot\n")
	paths := []string{
		"alfa.log",
		"build/inside.txt",
		"doc/draft.md",
		"doc/final.md",
		"keep.log",
		"local/secret.txt",
	}
	patterns, e := gitignore.ReadPatterns(osfs.New(root), nil)
	assert.FatalOnError(t, e)
	disk := git.PatternMatcher(patterns)
	warm := warm_tree.New(root).IgnoreMatcher()
	var expected []string
	var actual []string

	for _, p := range paths {
		if disk(p) {
			expected = append(expected, p)
		}

		if warm(p) {
			actual = append(actual, p)
		}
	}

	assert.Strings(
		t,
		[]string{
			"alfa.log",
			"build/inside.txt",
			"doc/draft.md",
			"local/secret.txt",
		},
		actual,
	)
	assert.Strings(t, expected, actual)
}

func TestWarmTreeSpeaksFileSystem(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.txt", "bravo\n")
	system_tester.New(t).Write(root, "charlie/delta.go", "package charlie\n")
	system.MakeDirectory(filepath.Join(root, "echo"))
	tree := warm_tree.New(root)
	assert.FatalOnError(
		t,
		fstest.TestFS(tree, "alfa.txt", "charlie", "charlie/delta.go", "echo"),
	)
	_, e := tree.Stat("foxtrot.txt")
	assert.True(t, errors.Is(e, fs.ErrNotExist))
	_, f := tree.Open("./alfa.txt")
	assert.True(t, errors.Is(f, fs.ErrInvalid))
	_, g := tree.ReadDir("alfa.txt")
	assert.True(t, errors.Is(g, fs.ErrInvalid))
}
