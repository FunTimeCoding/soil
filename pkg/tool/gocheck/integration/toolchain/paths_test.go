package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gocheck"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/integration/check_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/base"
	"path/filepath"
	"testing"
)

func TestPathsReportGivenFilesOnly(t *testing.T) {
	c := check_tester.New(t)
	o := option.New()
	o.Root = c.PathsModule()
	o.Index = t.TempDir()
	o.Paths = []string{"pkg/response/note.go"}
	printed := testutil.CaptureStdout(func() { gocheck.Print(c.Run(o), false) })
	assert.StringContains(t, "scope pkg/response/note.go", printed)
	assert.StringContains(
		t,
		"pkg/response/note.go:5: Missing blank line before return",
		printed,
	)
	assert.StringNotContains(t, "LinkResponse", printed)
	assert.StringNotContains(t, "doc/alfa.md", printed)
	assert.StringNotContains(t, "shout.go", printed)
}

func TestTestdataPathSkipsTypedStages(t *testing.T) {
	c := check_tester.New(t)
	o := option.New()
	o.Root = c.PathsModule()
	o.Index = t.TempDir()
	o.Paths = []string{"pkg/response/testdata/golf.go"}
	printed := testutil.CaptureStdout(func() { gocheck.Print(c.Run(o), false) })
	assert.StringNotContains(t, "goanalyze:", printed)
	assert.StringNotContains(t, "patterns", printed)
}

func TestDocumentPathsSkipTypedStages(t *testing.T) {
	c := check_tester.New(t)
	o := option.New()
	o.Root = c.PathsModule()
	o.Index = t.TempDir()
	o.Paths = []string{"doc"}
	printed := testutil.CaptureStdout(func() { gocheck.Print(c.Run(o), false) })
	assert.StringContains(
		t,
		"doc/alfa.md:3: Line exceeds the column width",
		printed,
	)
	assert.StringNotContains(t, "goanalyze:", printed)
	assert.StringNotContains(t, "note.go", printed)
}

func TestPathsLeavePackageWithUnnamedFindingsUncached(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	index := t.TempDir()
	o := option.New()
	o.Root = root
	o.Index = index
	o.Paths = []string{"pkg/naming/clean.go"}
	c.Run(o)
	again := option.New()
	again.Root = root
	again.Index = index
	again.Paths = []string{"pkg/naming/types.go"}
	printed := testutil.CaptureStdout(
		func() { gocheck.Print(c.Run(again), false) },
	)
	assert.StringContains(
		t,
		"pkg/naming/types.go:3: filename types.go does not match identity Hotel",
		printed,
	)
}

func TestPathsWithReachRefused(t *testing.T) {
	o := option.New()
	o.Root = t.TempDir()
	o.Paths = []string{"doc"}
	o.Transcript = "session.jsonl"
	_, e := gocheck.Run(t.Context(), o)
	assert.True(t, validation.Is(e))
}

func TestPathsWithReachRefusedBeforeDaemon(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	c.ServeSource(base.WithModule("example", root))
	o := option.New()
	o.Root = root
	o.Paths = []string{"doc"}
	o.Transcript = "session.jsonl"
	o.SourceDaemon = c.SourceDaemon()
	_, e := gocheck.Check(t.Context(), o)
	assert.True(t, validation.Is(e))
}

func TestPathsFixWritesGivenFilesOnly(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	o := option.New()
	o.Root = root
	o.Index = t.TempDir()
	o.Paths = []string{"pkg/response/note.go"}
	o.Fix = true
	c.Run(o)
	assert.String(
		t,
		"package response\n\nfunc Note() int {\n\tbravo := 1\n\n\treturn bravo\n}\n",
		testutil.ReadFile(t, filepath.Join(root, "pkg/response/note.go")),
	)
	assert.String(
		t,
		"package response\n\nimport strings \"strings\"\n\nfunc Shout(s string) string {\n\treturn strings.ToUpper(s)\n}\n",
		testutil.ReadFile(t, filepath.Join(root, "pkg/response/shout.go")),
	)
}

func TestPathsFixHoldsRenameReachingOutside(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	o := option.New()
	o.Root = root
	o.Index = t.TempDir()
	o.Paths = []string{"pkg/response/dir_name.go"}
	o.Fix = true
	printed := testutil.CaptureStdout(func() { gocheck.Print(c.Run(o), false) })
	assert.StringContains(
		t,
		"renaming dirName → directoryName would also change pkg/response/caller.go, pkg/response/directory_name.go",
		printed,
	)
	assert.String(
		t,
		"package response\n\nfunc Caller() string {\n\treturn dirName()\n}\n",
		testutil.ReadFile(t, filepath.Join(root, "pkg/response/caller.go")),
	)
	assert.True(
		t,
		system.FileExists(filepath.Join(root, "pkg/response/dir_name.go")),
	)
}

func TestPathsFixAppliesRenameWithinPaths(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	o := option.New()
	o.Root = root
	o.Index = t.TempDir()
	o.Paths = []string{"pkg/response"}
	o.Fix = true
	c.Run(o)
	assert.String(
		t,
		"package response\n\nfunc Caller() string {\n\treturn directoryName()\n}\n",
		testutil.ReadFile(t, filepath.Join(root, "pkg/response/caller.go")),
	)
	assert.True(
		t,
		system.FileExists(filepath.Join(root, "pkg/response/directory_name.go")),
	)
}

func TestDelegatedPathsMatchLocalRun(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	c.ServeSource(base.WithModule("example", root))
	local := option.New()
	local.Root = root
	local.Index = t.TempDir()
	local.Paths = []string{"pkg/response/note.go"}
	expected, e := gocheck.Run(t.Context(), local)
	assert.FatalOnError(t, e)
	remote := option.New()
	remote.Root = root
	remote.Paths = []string{"pkg/response/note.go"}
	remote.SourceDaemon = c.SourceDaemon()
	actual, delegated, f := gocheck.Delegate(t.Context(), remote)
	assert.FatalOnError(t, f)
	assert.True(t, delegated)
	assert.Exported(t, expected, actual)
}

func TestDelegatedCommentMatchesLocalRun(t *testing.T) {
	c := check_tester.New(t)
	root := c.PathsModule()
	c.ServeSource(base.WithModule("example", root))
	local := option.New()
	local.Root = root
	local.Index = t.TempDir()
	local.Paths = []string{"pkg/echo"}
	local.Comment = true
	expected, e := gocheck.Run(t.Context(), local)
	assert.FatalOnError(t, e)
	remote := option.New()
	remote.Root = root
	remote.Paths = []string{"pkg/echo"}
	remote.Comment = true
	remote.SourceDaemon = c.SourceDaemon()
	actual, delegated, f := gocheck.Delegate(t.Context(), remote)
	assert.FatalOnError(t, f)
	assert.True(t, delegated)
	assert.Exported(t, expected, actual)
}
