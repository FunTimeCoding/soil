package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
	"testing"
)

func TestMatchingEmptyQueryKeepsAll(t *testing.T) {
	d := metric_tester.New(t).Directory()
	assert.True(t, d.Matching("  ") == d)
}

func TestMatchingJobShowsWholeTarget(t *testing.T) {
	v := metric_tester.New(t).Directory().Matching("FOXTROT").Targets
	assert.Count(t, 1, v)
	assert.String(t, "foxtrot", v[0].Job)
	assert.Count(t, 1, v[0].Metrics)
}

func TestMatchingNamespaceShowsWholeTarget(t *testing.T) {
	v := metric_tester.New(t).Directory().Matching("kilo").Targets
	assert.Count(t, 1, v)
	assert.String(t, "lima", v[0].Metrics[0].Name)
}

func TestMatchingMetricNarrowsTarget(t *testing.T) {
	v := metric_tester.New(t).Directory().Matching("charlie").Targets
	assert.Count(t, 1, v)
	assert.Count(t, 1, v[0].Metrics)
	assert.String(t, "charlie_total", v[0].Metrics[0].Name)
}

func TestMatchingHelpLine(t *testing.T) {
	v := metric_tester.New(t).Directory().Matching("golf help").Targets
	assert.Count(t, 1, v)
	assert.String(t, "golf", v[0].Metrics[0].Name)
}

func TestMatchingEveryTermAcrossFields(t *testing.T) {
	v := metric_tester.New(t).Directory().Matching("bravo delta").Targets
	assert.Count(t, 1, v)
	assert.Count(t, 1, v[0].Metrics)
	assert.String(t, "delta_seconds_bucket", v[0].Metrics[0].Name)
}

func TestMatchingNothingHidesEveryTarget(t *testing.T) {
	d := metric_tester.New(t).Directory()
	assert.Count(t, 0, d.Matching("zulu").Targets)
}

func TestMatchingKeepsOwnAndFavourite(t *testing.T) {
	v := metric_tester.New(
		t,
		metric_tester.WithOwn("bravo"),
		metric_tester.WithFavourites("alfa"),
	).Directory().Matching("charlie").Targets
	assert.True(t, v[0].Own)
	assert.True(t, v[0].Favourite)
}
