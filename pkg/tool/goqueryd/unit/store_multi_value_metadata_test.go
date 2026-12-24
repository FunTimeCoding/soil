package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
	"testing"
)

func TestDocumentIsFoundByEitherOfItsValues(t *testing.T) {
	s := store_tester.New(t, store_tester.WithTaggedFixture())
	build := s.SearchKeyword(
		"quasar",
		10,
		"",
		false,
		store_tester.TagFilter(constant.FixtureBuildValue),
	)
	assert.Count(t, 2, build)
	groom := s.SearchKeyword(
		"quasar",
		10,
		"",
		false,
		store_tester.TagFilter("groom"),
	)
	assert.Count(t, 2, groom)
}

func TestAbsentValueMatchesNothing(t *testing.T) {
	s := store_tester.New(t, store_tester.WithTaggedFixture())
	assert.Count(
		t,
		0,
		s.SearchKeyword(
			"quasar",
			10,
			"",
			false,
			store_tester.TagFilter("absent"),
		),
	)
}

func TestTwoFiltersNarrowTogether(t *testing.T) {
	s := store_tester.New(t, store_tester.WithTaggedFixture())
	results := s.SearchKeyword(
		"quasar",
		10,
		"",
		false,
		map[string]string{
			constant.FixtureTagKey:    constant.FixtureBuildValue,
			constant.FixtureAuthorKey: "one",
		},
	)
	assert.Count(t, 1, results)
	assert.String(t, "Alfa", results[0].Title)
}

func TestReplaceRemovesDroppedValues(t *testing.T) {
	s := store_tester.New(t, store_tester.WithTaggedFixture())
	s.SetMetadata(
		"test",
		"alfa.md",
		map[string][]string{
			constant.FixtureTagKey: {constant.FixtureBuildValue},
		},
	)
	assert.Count(
		t,
		1,
		s.SearchKeyword(
			"quasar",
			10,
			"",
			false,
			store_tester.TagFilter("groom"),
		),
	)
}

func TestScalarKeyStaysScalar(t *testing.T) {
	s := store_tester.New(t, store_tester.WithTaggedFixture())
	filter := map[string]string{constant.FixtureAuthorKey: "one"}
	results := s.EnrichResults(
		s.SearchKeyword("quasar", 10, "", false, filter),
		filter,
	)
	assert.Count(t, 2, results)
	assert.Count(t, 1, results[0].Metadata[constant.FixtureAuthorKey])
}

func TestResultCarriesEveryValue(t *testing.T) {
	s := store_tester.New(t, store_tester.WithTaggedFixture())
	two := map[string]string{constant.FixtureAuthorKey: "two"}
	results := s.EnrichResults(
		s.SearchKeyword("quasar", 10, "", false, two),
		two,
	)
	assert.Count(t, 1, results)
	assert.Count(t, 1, results[0].Metadata[constant.FixtureTagKey])
	one := map[string]string{constant.FixtureAuthorKey: "one"}
	alfa := s.EnrichResults(s.SearchKeyword("quasar", 10, "", false, one), one)
	assert.Count(t, 2, alfa[0].Metadata[constant.FixtureTagKey])
}

func TestCollectionFacetsCountEachValue(t *testing.T) {
	s := store_tester.New(t, store_tester.WithTaggedFixture())
	facets := s.CollectionFacets("test", nil, 20, constant.FixtureTagKey)
	tag := store_tester.FindFacet(facets, constant.FixtureTagKey)
	assert.FatalNotNil(t, tag)
	assert.Integer(t, 2, tag.Distinct)
	assert.Integer(t, 2, tag.Values[constant.FixtureBuildValue])
	assert.Integer(t, 2, tag.Values["groom"])
}

func TestPanelQueryShape(t *testing.T) {
	s := store_tester.New(t, store_tester.WithTaggedFixture())
	filter := store_tester.TagFilter(constant.FixtureBuildValue)
	found := s.SearchKeyword("quasar", 10, "", false, filter)
	unread := s.EnrichResults(
		store.ExcludePaths(found, []string{"alfa.md"}),
		filter,
	)
	assert.Count(t, 1, unread)
	assert.String(t, "Bravo", unread[0].Title)
	assert.Count(t, 1, unread[0].Metadata[constant.FixtureTagKey])
}

func TestRepeatedValueStoresOnce(t *testing.T) {
	s := store_tester.New(t, store_tester.WithTaggedFixture())
	s.SetMetadata(
		"test",
		"alfa.md",
		map[string][]string{
			constant.FixtureTagKey: {
				constant.FixtureBuildValue,
				constant.FixtureBuildValue,
			},
		},
	)
	filter := store_tester.TagFilter(constant.FixtureBuildValue)
	results := s.EnrichResults(
		s.SearchKeyword("quasar", 10, "", false, filter),
		filter,
	)
	assert.Count(t, 2, results)
	assert.Count(t, 1, results[0].Metadata[constant.FixtureTagKey])
}
