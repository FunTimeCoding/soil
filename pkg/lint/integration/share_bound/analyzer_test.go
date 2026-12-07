package share_bound

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/share_bound"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"testing"
)

func TestShareBoundFlagsSharePastOne(t *testing.T) {
	results := testutil.Analyze(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		share_bound.Check,
	)
	testutil.AssertBlocked(t, results, 3)

	for _, text := range []string{
		"SampledShare holds 5",
		"LoadSecondsShare holds 1.18",
		"CrateWeightShare holds 2.6",
	} {
		testutil.AssertBlockedContains(t, results, text)
	}
}

func TestShareBoundLeavesSharePastNothing(t *testing.T) {
	results := testutil.Analyze(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		share_bound.Check,
	)

	for _, name := range []string{
		"ReturnedShare ",
		"WholeShare ",
		"ThirdShare ",
		"EmptyShare ",
	} {
		testutil.AssertNotBlockedContains(t, results, name)
	}
}

func TestShareBoundReadsOnlyLastWord(t *testing.T) {
	results := testutil.Analyze(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		share_bound.Check,
	)
	testutil.AssertNotBlockedContains(t, results, "OpenShareDays ")
	testutil.AssertNotBlockedContains(t, results, "ShareLimitCount ")
}

func TestShareBoundBoundsNoOtherQuantityWord(t *testing.T) {
	results := testutil.Analyze(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		share_bound.Check,
	)

	for _, name := range []string{
		"LoadSecondsRatio ",
		"CrateWeightFactor ",
		"SampledDivisor ",
		"RestockRate ",
		"ShelfReachGain ",
	} {
		testutil.AssertNotBlockedContains(t, results, name)
	}
}
