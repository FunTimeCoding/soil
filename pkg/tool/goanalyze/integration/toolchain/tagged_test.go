package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze/option"
	"path/filepath"
	"testing"
)

func TestStandaloneAnalyzeLoadsTaggedFiles(t *testing.T) {
	root, e := filepath.EvalSymlinks(t.TempDir())
	assert.FatalOnError(t, e)
	testutil.WriteModFile(t, root, "example")
	system_tester.New(t).Write(
		root,
		"pkg/response/note.go",
		"package response\n\ntype Note struct {\n\tBody string\n}\n",
	)
	system_tester.New(t).Write(
		root,
		"pkg/response/link.go",
		"//go:build custom\n\npackage response\n\ntype LinkResponse struct {\n\tName string\n}\n",
	)
	o := option.New()
	o.Root = root
	o.Patterns = []string{"./..."}
	o.Index = t.TempDir()
	r, f := goanalyze.Analyze(o)
	assert.FatalOnError(t, f)
	testutil.AssertBlockedContains(
		t,
		r,
		"struct LinkResponse repeats the bag's name response - rename it Link",
	)
}
