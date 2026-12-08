package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/lint/unit/repository_tester"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs"
	"os"
	"path/filepath"
	"testing"
)

func TestRepositoryExistsIndependentOfWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/a.md", "# A\n")
	system_tester.New(t).Write(root, "tmp/note.txt", "draft\n")
	system.MakeDirectory(filepath.Join(root, "empty"))
	system.MakeDirectory(filepath.Join(root, soil.ParentDirectory, "beside"))
	repo, _ := lint.Walk(root, option.New("", false))
	assert.String(t, filepath.Join(root, "doc"), repo.Absolute("doc"))
	assert.True(t, repo.Exists("doc"))
	assert.True(t, repo.Exists("doc/a.md"))
	assert.True(t, repo.Exists("tmp/note.txt"))
	assert.True(t, repo.Exists("empty"))
	assert.Boolean(t, false, repo.Exists("ghost"))
	assert.Boolean(t, false, repo.Exists(""))
	assert.True(t, repo.SiblingExists("../beside"))
	assert.Boolean(t, false, repo.SiblingExists("../ghost"))
	assert.Boolean(t, false, repo.SiblingExists(""))
	assert.Strings(t, nil, repo.Siblings)
	assert.Strings(t, nil, repo.ImplicitBases)
}

func TestRepositoryExistsAnswersFromWalk(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "doc/a.md", "# A\n")
	system.MakeDirectory(filepath.Join(root, "real"))
	assert.FatalOnError(
		t,
		os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "linked")),
	)
	repo, _ := lint.Walk(root, option.New("", false))
	system.MakeDirectory(filepath.Join(root, "late"))
	assert.Boolean(t, false, repo.Exists("late"))
	assert.True(t, repo.Exists("doc/"))
	assert.True(t, repo.Exists("doc/./"))
	assert.True(t, repo.Exists("linked"))
}

func TestRepositoryExistsIntoSiblingFromOneWalk(t *testing.T) {
	repo, sibling := repository_tester.New(t).Sibling()
	assert.True(t, repo.Exists("../bravo/pkg/charlie"))
	assert.True(t, repo.Exists("../bravo/pkg/empty"))
	assert.Boolean(t, false, repo.Exists("../bravo/ghost"))
	system.MakeDirectory(filepath.Join(sibling, "late"))
	assert.Boolean(t, false, repo.Exists("../bravo/late"))
}

func TestRepositoryLiteralInSiblingFromOneWalk(t *testing.T) {
	repo, _ := repository_tester.New(t).Sibling()
	assert.True(t, repo.Literal("../bravo/pkg", "delta echo"))
	assert.Boolean(t, false, repo.Literal("../bravo/pkg", "foxtrot golf"))
	assert.True(
		t,
		repo.Literal("../bravo/pkg/charlie/charlie.go", "delta echo"),
	)
}

func TestRepositoryLiteralInSiblingVanishedFileAbsent(t *testing.T) {
	repo, sibling := repository_tester.New(t).Sibling()
	assert.FatalOnError(
		t,
		os.Remove(
			filepath.Join(sibling, filepath.FromSlash("pkg/charlie/charlie.go")),
		),
	)
	assert.Boolean(t, false, repo.Literal("../bravo/pkg", "delta echo"))
}

func TestRepositoryKnowsSiblingTestNames(t *testing.T) {
	repo, _ := repository_tester.New(t).Sibling()
	assert.True(t, repo.Tests("TestCharlieKept"))
	assert.Boolean(t, false, repo.Tests("TestHiddenSkipped"))
	assert.Boolean(t, false, repo.Tests("TestScratchSkipped"))
}

func TestRepositoryLiteralInSiblingSkipsIgnoredFiles(t *testing.T) {
	repo, _ := repository_tester.New(t).Sibling()
	assert.True(t, repo.Literal("../bravo", "TestCharlieKept"))
	assert.Boolean(t, false, repo.Literal("../bravo", "TestScratchSkipped"))
}

func TestRepositoryLiteralInUnknownParentDirectory(t *testing.T) {
	repo, sibling := repository_tester.New(t).Sibling()
	system_tester.New(t).Write(
		filepath.Join(filepath.Dir(sibling), "charlie"),
		"pkg/foxtrot.go",
		"package foxtrot\n\nconst Route = \"/golf\"\n",
	)
	assert.True(t, repo.Literal("../charlie", "/golf"))
	assert.Boolean(t, false, repo.Literal("../charlie", "/hotel"))
}

func TestRepositoryExistsIntoNestedModule(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "go.mod", "module alfa\n")
	system_tester.New(t).Write(root, "graft/bravo/go.mod", "module bravo\n")
	system_tester.New(t).Write(
		root,
		"graft/bravo/taskfile.yaml",
		"version: 3\n",
	)
	system_tester.New(t).Write(root, "graft/charlie.txt", "charlie\n")
	repo, _ := lint.Walk(root, option.New("", false))
	assert.Strings(t, []string{"graft/bravo"}, repo.NestedModules)
	assert.Boolean(
		t,
		false,
		vfs.Exists(repo.Files, "graft/bravo/taskfile.yaml"),
	)
	assert.True(t, repo.Exists("graft/bravo"))
	assert.True(t, repo.Exists("graft/bravo/go.mod"))
	assert.True(t, repo.Exists("graft/bravo/taskfile.yaml"))
	assert.Boolean(t, false, repo.Exists("graft/bravo/ghost.yaml"))
	assert.Boolean(t, false, repo.Exists("graft/bravoghost.txt"))
	assert.True(t, repo.Exists("graft/charlie.txt"))
}
