package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/types/matcher"
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/prometheus_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"slices"
	"testing"
)

func TestSelectorsFromParsedQuery(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureParsedQuery),
	)
	v, e := prometheus_tester.New(t, s.URL).Selectors(
		t.Context(),
		"rate(charlie_total[5m]) / (bravo_total + alfa * alfa)",
	)
	assert.FatalOnError(t, e)
	var names []string

	for _, n := range v {
		names = append(names, n.Name)
	}

	slices.Sort(names)
	assert.Strings(
		t,
		[]string{"alfa", "alfa", "bravo_total", "charlie_total"},
		names,
	)
	assert.String(t, "/api/v1/parse_query", s.Last().URL.Path)
	assert.String(
		t,
		"rate(charlie_total[5m]) / (bravo_total + alfa * alfa)",
		s.Last().URL.Query().Get("query"),
	)
}

func TestSelectorReadsItsMatchers(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureParsedQuery),
	)
	v, e := prometheus_tester.New(t, s.URL).Selectors(t.Context(), "bravo")
	assert.FatalOnError(t, e)
	var bravo *selector.Selector

	for _, n := range v {
		if n.Name == "bravo_total" {
			bravo = n
		}
	}

	assert.FatalNotNil(t, bravo)
	assert.True(t, bravo.Admits(map[string]string{"job": "delta"}))
	assert.False(t, bravo.Admits(map[string]string{"job": "echo"}))
}

func TestSelectorWithoutMatchersAdmitsEveryTarget(t *testing.T) {
	assert.True(
		t,
		selector.New("foxtrot").Admits(map[string]string{"job": "golf"}),
	)
}

func TestSelectorIgnoresLabelsNotAsked(t *testing.T) {
	s := selector.New(
		"foxtrot",
		matcher.New("instance", constant.MatchEqual, "hotel"),
	)
	assert.True(t, s.Admits(map[string]string{"job": "golf"}))
}

func TestMatcherEqual(t *testing.T) {
	m := matcher.New(constant.JobLabel, constant.MatchEqual, "india")
	assert.True(t, m.Admits("india"))
	assert.False(t, m.Admits("juliet"))
}

func TestMatcherNotEqual(t *testing.T) {
	m := matcher.New(constant.JobLabel, constant.MatchNotEqual, "india")
	assert.True(t, m.Admits("juliet"))
	assert.False(t, m.Admits("india"))
}

func TestMatcherRegexAnchored(t *testing.T) {
	assert.True(
		t,
		matcher.New(constant.JobLabel, constant.MatchRegex, "ind.*").Admits(
			"india",
		),
	)
	assert.False(
		t,
		matcher.New(constant.JobLabel, constant.MatchRegex, "ind").Admits(
			"india",
		),
	)
}

func TestMatcherNotRegex(t *testing.T) {
	m := matcher.New(constant.JobLabel, constant.MatchNotRegex, "kilo|lima")
	assert.True(t, m.Admits("india"))
	assert.False(t, m.Admits("lima"))
}
