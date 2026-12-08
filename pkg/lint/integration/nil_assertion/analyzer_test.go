package nil_assertion

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/nil_assertion"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/unit/lint_tester"
	"path/filepath"
	"slices"
	"testing"
)

func TestNilAssertionFlagsEachShape(t *testing.T) {
	results := testutil.Analyze(
		t,
		lint_tester.New(t).StubbedSoil(),
		nil_assertion.Check,
	)
	testutil.AssertBlocked(t, results, 13)

	for _, text := range []string{
		"assert.True(t, e == nil) compares with nil by hand - use assert.FatalOnError",
		"assert.True(t, e != nil) compares with nil by hand - use assert.Error",
		"assert.True(t, p == nil) compares with nil by hand - use assert.Nil",
		"assert.True(t, nil != p) compares with nil by hand - use assert.NotNil",
		"assert.True(t, f == nil) compares with nil by hand - use assert.Nil",
		"assert.Nil(t, e) checks an error with a nil helper - use assert.FatalOnError",
		"assert.NotNil(t, e) checks an error with a nil helper - use assert.Error",
		"assert.FatalOnError(t, f) takes *example.Failure, whose nil pointer is not a nil error - use assert.Nil",
		"assert.Error(t, f) takes *example.Failure, whose nil pointer is not a nil error - use assert.NotNil",
		"assert.NotNil(t, p) keeps going when it fails, and line 22 reads p.Name",
		"assert.NotNil(t, r.Body) keeps going when it fails, and line 29 reads r.Body.Length",
		"assert.NotNil(t, list) keeps going when it fails, and line 35 reads list[0]",
		"assert.NotNil(t, found) keeps going when it fails, and line 15 reads found.Name",
	} {
		testutil.AssertBlockedContains(t, results, text)
	}
}

func TestNilAssertionSparesCleanShapes(t *testing.T) {
	results := testutil.Analyze(
		t,
		lint_tester.New(t).StubbedSoil(),
		nil_assertion.Check,
	)

	for _, c := range results.Entries {
		assert.False(
			t,
			slices.Contains(
				[]string{"clean_test.go", "generated_test.go"},
				filepath.Base(c.Path),
			),
		)
	}
}
