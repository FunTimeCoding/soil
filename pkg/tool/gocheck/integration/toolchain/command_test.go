package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/integration/check_tester"
	"path/filepath"
	"testing"
)

func TestCommandChecksGivenPaths(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	printed, _, code := c.Command(
		t.TempDir(),
		"--root",
		root,
		"pkg/response/note.go",
	)
	assert.Integer(t, 1, code)
	assert.StringContains(
		t,
		"pkg/response/note.go:5: Missing blank line before return",
		printed,
	)
	assert.StringNotContains(t, "LinkResponse", printed)
}

func TestCommandMissingPathExits(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	_, failure, code := c.Command(t.TempDir(), "--root", root, "nowhere.md")
	assert.Integer(t, 1, code)
	assert.StringContains(t, "path does not exist", failure)
}

func TestUncheckedCommandListsReferences(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	printed, _, _ := c.Command(
		t.TempDir(),
		constant.UncheckedCommand,
		"--root",
		root,
		"doc",
	)
	assert.StringContains(
		t,
		"doc/bravo.md:3: unchecked external example.org/charlie",
		printed,
	)
}

func TestRenameCommandPreviewsUntilFix(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	home := t.TempDir()
	use := filepath.Join(root, "pkg/letter/use.go")
	printed, _, _ := c.Command(
		home,
		constant.RenameCommand,
		"--root",
		root,
		"pkg/letter",
	)
	assert.StringContains(t, "renamed h → r", printed)
	assert.StringContains(t, "func Use(h *Router)", testutil.ReadFile(t, use))
	c.Command(
		home,
		constant.RenameCommand,
		"--fix",
		"--root",
		root,
		"pkg/letter",
	)
	assert.StringContains(t, "func Use(r *Router)", testutil.ReadFile(t, use))
}

func TestRenameCommandOnDocumentsRenamesNothing(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	c.Command(
		t.TempDir(),
		constant.RenameCommand,
		"--fix",
		"--root",
		root,
		"doc",
	)
	assert.StringContains(
		t,
		"func Use(h *Router)",
		testutil.ReadFile(t, filepath.Join(root, "pkg/letter/use.go")),
	)
}

func TestReportCommandListsUnknownSegments(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	printed, _, _ := c.Command(
		t.TempDir(),
		constant.ReportCommand,
		"--root",
		root,
		"pkg/letter",
	)
	assert.StringContains(t, "zorblax", printed)
}

func TestReportCommandWithoutPathsCoversTree(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	printed, _, _ := c.Command(
		t.TempDir(),
		constant.ReportCommand,
		"--root",
		root,
	)
	assert.StringContains(t, "zorblax", printed)
}

func TestAuditCommandPrintsTable(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	printed, _, _ := c.Command(
		t.TempDir(),
		constant.AuditCommand,
		"--root",
		root,
		"--table",
	)
	assert.StringContains(t, "SERVICE", printed)
}

func TestCommentFlagIncludesStrayComment(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	home := t.TempDir()
	without, _, _ := c.Command(home, "--root", root, "pkg/echo")
	assert.StringNotContains(t, "narrates the obvious", without)
	with, _, _ := c.Command(home, "--root", root, "--comment", "pkg/echo")
	assert.StringContains(t, "narrates the obvious", with)
}

func TestSummaryFlagFoldsFixedFindingsIntoPath(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	printed, _, _ := c.Command(
		t.TempDir(),
		"--root",
		root,
		"--fix",
		"--summary",
		"pkg/response/note.go",
	)
	assert.StringContains(t, "\npkg/response/note.go\n", printed)
	assert.StringNotContains(t, "Missing blank line before return", printed)
}
