package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"testing"
)

func TestPrintResultsBlockedReturnsTrue(t *testing.T) {
	entries := []*concern.Concern{
		concern.NewFile(
			constant.ExampleConcernKey,
			"finding",
			"pkg/foo.go",
			false,
		),
	}
	testutil.CaptureStdout(
		func() {
			assert.True(t, output.PrintResults(entries, false))
		},
	)
}

func TestPrintResultsAppliedReturnsFalse(t *testing.T) {
	entries := []*concern.Concern{
		concern.NewFile(constant.ExampleConcernKey, "fixed", "pkg/foo.go", true),
	}
	testutil.CaptureStdout(
		func() {
			assert.False(t, output.PrintResults(entries, false))
		},
	)
}

func TestPrintResultsEmptyReturnsFalse(t *testing.T) {
	assert.False(t, output.PrintResults(nil, false))
}

func TestPrintResultsVerboseShowsAll(t *testing.T) {
	entries := []*concern.Concern{
		concern.NewFile("a", "applied fix", "pkg/foo.go", true),
		concern.NewFile("b", "blocked finding", "pkg/bar.go", false),
	}
	result := testutil.CaptureStdout(
		func() {
			output.PrintResults(entries, false)
		},
	)
	assert.String(
		t,
		"pkg/bar.go: blocked finding\npkg/foo.go: applied fix (auto-fixed)\n",
		result,
	)
}

func TestPrintResultsSummaryDeduplicatesApplied(t *testing.T) {
	entries := []*concern.Concern{
		concern.NewFile("a", "first", "pkg/foo.go", true),
		concern.NewFile("b", "second", "pkg/foo.go", true),
	}
	result := testutil.CaptureStdout(
		func() {
			output.PrintResults(entries, true)
		},
	)
	assert.String(t, "pkg/foo.go\n", result)
}

func TestPrintResultsSummaryShowsBlockedDetailed(t *testing.T) {
	entries := []*concern.Concern{
		concern.NewFile("a", "applied", "pkg/foo.go", true),
		concern.NewFile("b", "blocked", "pkg/bar.go", false),
	}
	result := testutil.CaptureStdout(
		func() {
			output.PrintResults(entries, true)
		},
	)
	assert.String(t, "pkg/bar.go: blocked\npkg/foo.go\n", result)
}

func TestPrintResultsSortsByPathThenLine(t *testing.T) {
	entries := []*concern.Concern{
		concern.NewLine("a", "late", "pkg/foo.go", 9, "", false),
		concern.NewLine("b", "other", "pkg/bar.go", 3, "", false),
		concern.NewLine("c", "early", "pkg/foo.go", 2, "", false),
	}
	result := testutil.CaptureStdout(
		func() {
			output.PrintResults(entries, false)
		},
	)
	assert.String(
		t,
		"pkg/bar.go:3: other\npkg/foo.go:2: early\npkg/foo.go:9: late\n",
		result,
	)
}

func TestPrintResultsLineLevel(t *testing.T) {
	entries := []*concern.Concern{
		concern.NewLine(
			constant.ExampleConcernKey,
			"finding",
			"pkg/foo.go",
			42,
			"",
			false,
		),
	}
	result := testutil.CaptureStdout(
		func() {
			output.PrintResults(entries, false)
		},
	)
	assert.String(t, "pkg/foo.go:42: finding\n", result)
}
