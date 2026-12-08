package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	resolveOption "github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/goanalyze"
	goanalyzeOption "github.com/funtimecoding/soil/pkg/tool/goanalyze/option"
	"github.com/funtimecoding/soil/pkg/tool/gofix"
	gofixOption "github.com/funtimecoding/soil/pkg/tool/gofix/option"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"os"
	"path/filepath"
	"testing"
)

func TestScopedLoadHandedToFixServesScopedAnalysis(t *testing.T) {
	root, e := filepath.EvalSymlinks(t.TempDir())
	assert.FatalOnError(t, e)
	testutil.WriteModFile(t, root, "example")
	system_tester.New(t).Write(
		root,
		"pkg/response/types.go",
		"package response\n\ntype LinkResponse struct {\n\tName string\n}\n\ntype Note struct {\n\tBody string\n}\n",
	)
	system_tester.New(t).Write(
		root,
		"pkg/other/other.go",
		"package other\n\ntype FoxtrotOther struct {\n\tName string\n}\n\ntype Golf struct {\n\tBody string\n}\n",
	)
	patterns := []string{"./pkg/response"}
	directory := t.TempDir()
	reported, f := resolve.ListPackages(
		root,
		build_tag.Discover(os.DirFS(root)),
		patterns...)
	assert.FatalOnError(t, f)
	l := resolveOption.New(root, build_tag.Discover(os.DirFS(root)))
	l.Source = load_source.New(nil)
	loaded, set, g := resolve.Load(l, patterns...)
	assert.FatalOnError(t, g)
	handle := index.New(
		directory,
		warm_forest.New(),
		root,
		goanalyze.Kinds()...)
	fix := gofixOption.New()
	fix.Root = root
	fix.Patterns = patterns
	fix.Diff = true
	fix.Index = directory
	fix.Reported = reported
	fix.Snapshot = handle
	fix.Loaded = loaded
	fix.FileSet = set
	fix.Source = l.Source
	w, failed := gofix.RunDefault(fix, output.NewResultsWithDirectory(root))
	assert.FatalOnError(t, failed)
	remembered, source, okay := gofix.RememberedLoad(w, root, patterns)
	assert.True(t, okay)
	assert.True(t, remembered[0] == loaded[0])
	assert.True(t, source == l.Source)
	analyze := goanalyzeOption.New()
	analyze.Root = root
	analyze.Patterns = patterns
	analyze.Index = directory
	shared := goanalyze.AnalyzeLoaded(
		analyze,
		remembered,
		source,
		reported,
		handle,
	)
	fresh, h := goanalyze.Analyze(analyze)
	assert.FatalOnError(t, h)
	testutil.AssertBlockedContains(
		t,
		shared,
		"struct LinkResponse repeats the bag's name response - rename it Link",
	)
	testutil.AssertNotBlockedContains(t, shared, "FoxtrotOther")
	assert.Integer(t, len(fresh.Entries), len(shared.Entries))
}
