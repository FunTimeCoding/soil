package root_context

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/integration/root_context/root_context_tester"
	"testing"
)

func TestOnlyMarkedRootPasses(t *testing.T) {
	results := root_context_tester.Check(t)
	testutil.AssertBlocked(t, results, 3)
	testutil.AssertLineBlocked(t, results, "rooted.go", 6)
	testutil.AssertLineBlocked(t, results, "undecided.go", 6)
	testutil.AssertBlockedContains(t, results, "take the caller's context")
}

func TestMarkerForAnotherKeyDoesNotSuppress(t *testing.T) {
	testutil.AssertLineBlocked(
		t,
		root_context_tester.Check(t),
		"restricted.go",
		6,
	)
}
