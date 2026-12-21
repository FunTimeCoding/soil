package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/lint/unit/lint_tester"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"testing"
)

func TestFlagged(t *testing.T) {
	results := lint_tester.New(t).UnclosedResource("testdata/src/flagged")
	testutil.AssertBlocked(t, results, 24)
	testutil.AssertBlockedContains(t, results, "conditional is never closed")
	testutil.AssertBlockedContains(t, results, "owned is never closed")
	testutil.AssertBlockedContains(t, results, "fromAny is never closed")
	testutil.AssertBlockedContains(t, results, "fromSlice is never closed")
	testutil.AssertBlockedContains(
		t,
		results,
		"factory Make returns c, which it did not build",
	)
	testutil.AssertBlockedContains(t, results, "PanicClose(r.Body)")
	testutil.AssertBlockedContains(t, results, "local is never closed")
	testutil.AssertBlockedContains(t, results, "c is never closed")
	testutil.AssertBlockedContains(
		t,
		results,
		"newClient() is never closed; assign it",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"newClient() passed to use is never closed",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"newClient() passed to newSettings is never closed",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"newPool() is never closed; assign it",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"newPoolBuilder().Insecure().Build() is never closed; assign it",
	)
}

func TestClean(t *testing.T) {
	testutil.AssertBlocked(
		t,
		lint_tester.New(t).UnclosedResource("testdata/src/clean"),
		0,
	)
}

func TestArrangedInSeparateLoad(t *testing.T) {
	testutil.AssertBlocked(
		t,
		lint_tester.New(t).UnclosedResource("testdata/src/elsewhere"),
		0,
	)
}

func TestArrangedByConstructor(t *testing.T) {
	testutil.AssertBlocked(
		t,
		lint_tester.New(t).UnclosedResource("testdata/src/arranged"),
		0,
	)
}

func TestEmbeddedWithoutOwnership(t *testing.T) {
	results := lint_tester.New(t).UnclosedResource("testdata/src/embedded")
	testutil.AssertBlocked(t, results, 3)
	testutil.AssertBlockedContains(
		t,
		results,
		"Arranged embeds newServer(t), which it neither builds nor releases",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"Handed embeds s, which it neither builds nor releases",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"Assigned embeds s, which it neither builds nor releases",
	)
}

func TestInertTypesCarryNoObligation(t *testing.T) {
	results := lint_tester.New(t).UnclosedResource("testdata/src/inert")
	testutil.AssertBlocked(t, results, 15)

	for _, name := range []string{
		"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n",
		"o",
	} {
		testutil.AssertBlockedContains(
			t,
			results,
			join.Empty(name, " is never closed"),
		)
	}
}

func TestFactoryReturnsWhatItBuilds(t *testing.T) {
	results := lint_tester.New(t).UnclosedResource("testdata/src/factory")
	testutil.AssertBlocked(t, results, 11)

	for _, returned := range []string{
		"returns r,",
		"returns h.resource,",
		"returns arranged(t),",
		"returns c,",
		"returns k,",
		"returns a,",
		"returns arrangedValue,",
		"returns first,",
	} {
		testutil.AssertBlockedContains(t, results, returned)
	}
}

func TestTransferredWithoutRelease(t *testing.T) {
	results := lint_tester.New(t).UnclosedResource("testdata/src/transferred")
	testutil.AssertBlocked(t, results, 13)
	testutil.AssertBlockedContains(
		t,
		results,
		"Bag holds resource but has no Close to release it",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"Pair.Close never releases second",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"Hider.reader holds *os.File behind io.Reader, which has no Close",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"Pool.Close never releases members",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"List.Close never releases items",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"Watched.Close never releases resource",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"Shell.Close never releases inner",
	)
	testutil.AssertBlockedContains(
		t,
		results,
		"Outer.Close is promoted from Base and never releases extra",
	)
}

func TestTransferredAndReleased(t *testing.T) {
	testutil.AssertBlocked(
		t,
		lint_tester.New(t).UnclosedResource("testdata/src/released"),
		0,
	)
}

func TestTransferredAcrossPackages(t *testing.T) {
	results := lint_tester.New(t).UnclosedResource("testdata/src/handed")
	testutil.AssertBlocked(t, results, 1)
	testutil.AssertBlockedContains(
		t,
		results,
		"Leaky.Close never releases Resource",
	)
}
