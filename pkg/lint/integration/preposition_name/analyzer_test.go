package preposition_name

import (
	"github.com/funtimecoding/soil/pkg/lint/analyzer/preposition_name"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"testing"
)

func TestPrepositionNameFlagsTable(t *testing.T) {
	results := testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		preposition_name.Check,
	)
	testutil.AssertBlocked(t, results, 65)

	for _, text := range []string{
		`OwnedBy carries "by"`,
		`From carries "from"`,
		`To carries "to"`,
		`PackOf carries "of"`,
		`ItemByName carries "by"`,
		`PriceOf carries "of"`,
		`valueAt carries "at"`,
		`scaledTo carries "to"`,
		`nameFromItem carries "from"`,
		`openAt carries "at"`,
		`RecentOrdersFor carries "for"`,
		`loadOn carries "on"`,
		`ReservedUntil carries "until"`,
		`SaveFor carries "for"`,
		`releaseFromList carries "from"`,
		`OpenedAt carries "at"`,
		`ShippedAt carries "at"`,
		`AddToList carries "to"`,
		`HeightToWidth carries "to"`,
		`FromName carries "from"`,
		`NewFromName carries "from"`,
		`PanicOnError carries "on"`,
		`FatalOnZero carries "on"`,
	} {
		testutil.AssertBlockedContains(t, results, text)
	}
}

func TestPrepositionNameLeavesBoundaries(t *testing.T) {
	results := testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		preposition_name.Check,
	)

	for _, name := range []string{
		"OrdersPerDay ",
		"TestItemByNameForEmptyStore ",
		"ClientByName ",
	} {
		testutil.AssertNotBlockedContains(t, results, name)
	}
}

func TestPrepositionNameSparesOnlyForeignInterfaces(t *testing.T) {
	results := testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		preposition_name.Check,
	)
	testutil.AssertNotBlockedContains(t, results, "WriteTo ")
	testutil.AssertLineBlocked(t, results, "outside.go", 25)
}

func TestPrepositionNameFlagsStatesAndMoments(t *testing.T) {
	results := testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		preposition_name.Check,
	)

	for _, text := range []string{
		`CreatedAt carries "at"`,
		`SeenAt carries "at"`,
		"OnSaleUntil carries",
		`ForSale carries "for"`,
		`AtCapacity carries "at"`,
		`RestockAt carries "at"`,
		`ShipsAt carries "at"`,
		`ClosedAt carries "at"`,
		`ResaleFrom carries "from"`,
		`dayOf carries "of"`,
	} {
		testutil.AssertBlockedContains(t, results, text)
	}
}

func TestPrepositionNameChecksConstantsAndVariables(t *testing.T) {
	results := testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		preposition_name.Check,
	)

	for _, text := range []string{
		`DaysOfYear carries "of"`,
		`AtDoorCondition carries "at"`,
		`PriceByLabel carries "by"`,
		`aisleOfDay carries "of"`,
		`ShelvedAtColumn carries "at"`,
		`ShelvedAt carries "at"`,
		`StockedAtIndex carries "at"`,
	} {
		testutil.AssertBlockedContains(t, results, text)
	}
}

func TestPrepositionNameChecksParametersAndLocals(t *testing.T) {
	results := testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		preposition_name.Check,
	)

	for _, text := range []string{
		`byName carries "by"`,
		`sinceOpen carries "since"`,
		`labelsByCrate carries "by"`,
		`labelByName carries "by"`,
		`seenAt carries "at"`,
	} {
		testutil.AssertBlockedContains(t, results, text)
	}

	for _, name := range []string{
		"from carries",
		"to carries",
		"since carries",
	} {
		testutil.AssertNotBlockedContains(t, results, name)
	}
}

func TestPrepositionNameFlagsAnsweredWords(t *testing.T) {
	results := testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		preposition_name.Check,
	)

	for _, text := range []string{
		`VersionsSince carries "since"`,
		`ItemsInAisle carries "in"`,
		`walkThrough carries "through"`,
		`RestockAfter carries "after"`,
		`SoldSince carries "since"`,
		`ExpiresBefore carries "before"`,
		`OrdersWithoutReceipt carries "without"`,
		`GapBetween carries "between"`,
		`CheapestAmong carries "among"`,
		`TurnToward carries "toward"`,
		`LabelsInside carries "inside"`,
		`LabelsOutside carries "outside"`,
		`CrateWithLabel carries "with"`,
	} {
		testutil.AssertBlockedContains(t, results, text)
	}

	testutil.AssertNotBlockedContains(t, results, "LookUp ")
}

func TestPrepositionNameSparesWithOnlyInOptionShapes(t *testing.T) {
	results := testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		preposition_name.Check,
	)

	for _, name := range []string{
		"WithShelfLabel ",
		"WithOpen ",
		"WithLabelText ",
		"WithAisle ",
		"WithCrate ",
		"WithDepth ",
	} {
		testutil.AssertNotBlockedContains(t, results, name)
	}

	for _, text := range []string{
		`WithCount carries "with"`,
		`WithNote carries "with"`,
		`NewWithLabel carries "with"`,
		`WithTimeout carries "with"`,
	} {
		testutil.AssertBlockedContains(t, results, text)
	}
}

func TestPrepositionNameSparesInOpeningQuestion(t *testing.T) {
	results := testutil.AnalyzeFaces(
		t,
		testutil.PrepareTestPackage(t, "testdata/src/example"),
		preposition_name.Check,
	)
	testutil.AssertNotBlockedContains(t, results, "InStock ")
	testutil.AssertBlockedContains(t, results, `InCart carries "in"`)
	testutil.AssertBlockedContains(t, results, `StockedInAisle carries "in"`)
}
