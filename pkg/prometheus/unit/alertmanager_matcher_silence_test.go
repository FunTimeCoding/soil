package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/alertmanager_tester"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/silence_server"
	"github.com/prometheus/alertmanager/matcher/parse"
	"testing"
	"time"
)

func TestMatcherSilencePostsRuleAndMatchers(t *testing.T) {
	s := silence_server.New(t, "[]")
	hotel := alertmanager_tester.Rules("Hotel")
	narrow, e := parse.Matchers(`instance="quebec"`)
	assert.FatalOnError(t, e)
	_, f := alertmanager_tester.New(t, s.URL).
		SetMatcherSilence(
			t.Context(),
			"Hotel",
			narrow,
			"lima",
			"",
			time.Hour,
			hotel,
		)
	assert.FatalOnError(t, f)
	posted := s.Posted()
	assert.Count(t, 1, posted)
	assert.StringContains(t, `"value":"Hotel"`, posted[0])
	assert.StringContains(t, `"name":"instance"`, posted[0])
	assert.StringContains(t, `"value":"quebec"`, posted[0])
	assert.StringNotContains(t, `"id"`, posted[0])
}

func TestMatcherSilenceExtendsSameSet(t *testing.T) {
	s := silence_server.New(t, constant.FixtureNarrowedSilences)
	hotel := alertmanager_tester.Rules("Hotel")
	narrow, e := parse.Matchers(`instance="quebec"`)
	assert.FatalOnError(t, e)
	_, f := alertmanager_tester.New(t, s.URL).
		SetMatcherSilence(
			t.Context(),
			"Hotel",
			narrow,
			"lima",
			"",
			time.Hour,
			hotel,
		)
	assert.FatalOnError(t, f)
	assert.StringContains(t, `"id":"India"`, s.Posted()[0])
}

func TestMatcherSilenceLeavesOtherInstance(t *testing.T) {
	s := silence_server.New(t, constant.FixtureNarrowedSilences)
	hotel := alertmanager_tester.Rules("Hotel")
	narrow, e := parse.Matchers(`instance="papa"`)
	assert.FatalOnError(t, e)
	_, f := alertmanager_tester.New(t, s.URL).
		SetMatcherSilence(
			t.Context(),
			"Hotel",
			narrow,
			"lima",
			"",
			time.Hour,
			hotel,
		)
	assert.FatalOnError(t, f)
	assert.StringNotContains(t, `"id"`, s.Posted()[0])
}

func TestRuleSilenceLeavesNarrowedSilence(t *testing.T) {
	s := silence_server.New(t, constant.FixtureNarrowedSilences)
	hotel := alertmanager_tester.Rules("Hotel")
	_, e := alertmanager_tester.New(t, s.URL, alertmanager.WithAuthor("lima")).
		SetSilence(t.Context(), "Hotel", "", time.Hour, hotel)
	assert.FatalOnError(t, e)
	posted := s.Posted()[0]
	assert.StringNotContains(t, `"id"`, posted)
	assert.StringNotContains(t, `"instance"`, posted)
}

func TestMatcherSilenceRegexAndNegation(t *testing.T) {
	s := silence_server.New(t, "[]")
	hotel := alertmanager_tester.Rules("Hotel")
	narrow, e := parse.Matchers(`namespace=~"tango|uniform", job!="mike"`)
	assert.FatalOnError(t, e)
	_, f := alertmanager_tester.New(t, s.URL).
		SetMatcherSilence(
			t.Context(),
			"Hotel",
			narrow,
			"lima",
			"",
			time.Hour,
			hotel,
		)
	assert.FatalOnError(t, f)
	posted := s.Posted()[0]
	assert.StringContains(
		t,
		`{"isEqual":true,"isRegex":true,"name":"namespace","value":"tango|uniform"}`,
		posted,
	)
	assert.StringContains(
		t,
		`{"isEqual":false,"isRegex":false,"name":"job","value":"mike"}`,
		posted,
	)
}

func TestMatcherSilenceRefusesAlertnameMatcher(t *testing.T) {
	s := silence_server.New(t, "[]")
	hotel := alertmanager_tester.Rules("Hotel")
	narrow, e := parse.Matchers(`alertname="November"`)
	assert.FatalOnError(t, e)
	_, f := alertmanager_tester.New(t, s.URL).
		SetMatcherSilence(
			t.Context(),
			"Hotel",
			narrow,
			"lima",
			"",
			time.Hour,
			hotel,
		)
	assert.True(t, validation.Is(f))
	assert.Count(t, 0, s.Posted())
}

func TestMatcherSilenceNamesAuthorGiven(t *testing.T) {
	s := silence_server.New(t, "[]")
	hotel := alertmanager_tester.Rules("Hotel")
	_, e := alertmanager_tester.New(t, s.URL, alertmanager.WithAuthor("mike")).
		SetMatcherSilence(
			t.Context(),
			"Hotel",
			nil,
			"lima",
			"",
			time.Hour,
			hotel,
		)
	assert.FatalOnError(t, e)
	assert.StringContains(t, `"createdBy":"lima"`, s.Posted()[0])
}

func TestMatcherSilenceWithoutAuthorRefused(t *testing.T) {
	s := silence_server.New(t, "[]")
	hotel := alertmanager_tester.Rules("Hotel")
	_, e := alertmanager_tester.New(t, s.URL).
		SetMatcherSilence(t.Context(), "Hotel", nil, "", "", time.Hour, hotel)
	assert.True(t, validation.Is(e))
	assert.Count(t, 0, s.Posted())
}

func TestMatcherSilenceRefusesUnknownRule(t *testing.T) {
	s := silence_server.New(t, "[]")
	hotel := alertmanager_tester.Rules("Hotel")
	_, e := alertmanager_tester.New(t, s.URL).
		SetMatcherSilence(
			t.Context(),
			"Oscar",
			nil,
			"lima",
			"",
			time.Hour,
			hotel,
		)
	assert.True(t, validation.Is(e))
	assert.Count(t, 0, s.Posted())
}
