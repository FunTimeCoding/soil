package value_return

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/value_return"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/lint/unit/lint_tester"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"testing"
)

func TestBlocked(t *testing.T) {
	testutil.AssertBlocked(t, lint_tester.New(t).ValueReturn(), 5)
}

func TestMarkedTypeIsNotFlagged(t *testing.T) {
	testutil.AssertNotBlockedContains(
		t,
		lint_tester.New(t).ValueReturn(),
		"MarkedByValue",
	)
}

func TestDirectiveWithoutReasonIsStillFlagged(t *testing.T) {
	testutil.AssertBlockedContains(
		t,
		lint_tester.New(t).ValueReturn(),
		"BareDirectiveByValue",
	)
}

func TestMarkedTypeReadFromOverlay(t *testing.T) {
	results := lint_tester.New(t).ShiftedValueReturn(soil.CurrentDirectory)
	testutil.AssertNotBlockedContains(t, results, "MarkedByValue")
	testutil.AssertBlockedContains(t, results, "UnmarkedByValue")
}

func TestMarkedTypeReadFromLoadedSyntax(t *testing.T) {
	results := lint_tester.New(t).ShiftedValueReturn("./...")
	testutil.AssertNotBlockedContains(t, results, "MarkedByValue")
	testutil.AssertBlockedContains(t, results, "UnmarkedByValue")
}

func TestMarkedTypeJudgedAsLoadedAfterDiskChanged(t *testing.T) {
	directory := testutil.PrepareTestPackage(t, "testdata/src/example")
	loaded, _, e := resolve.Load(option.New(directory, nil), "./...")
	assert.FatalOnError(t, e)
	system_tester.New(t).Write(
		directory,
		"inner/marked.go",
		"package inner\n\ntype Marked struct {\n\tValue int\n}\n",
	)
	s := load_source.New(nil, loaded...)
	results := output.NewResultsWithDirectory(directory)

	for _, p := range resolve.PreferTestVariants(loaded) {
		if p.Name == "example" {
			value_return.Check(p, results, s)
		}
	}

	testutil.AssertNotBlockedContains(t, results, "MarkedByValue")
}

func TestTypeDeclaredBesideMarkedOneIsStillFlagged(t *testing.T) {
	testutil.AssertBlockedContains(
		t,
		lint_tester.New(t).ValueReturn(),
		"UnmarkedByValue",
	)
}
