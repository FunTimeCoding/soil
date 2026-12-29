package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/alertmanager_tester"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/silence_server"
	"testing"
)

func TestRuleWithoutSilenceIsNotFound(t *testing.T) {
	s := silence_server.New(t, constant.FixtureNarrowedSilences)
	_, e := alertmanager_tester.New(t, s.URL).RuleSilence(t.Context(), "Kilo")
	assert.True(t, not_found.Is(e))
}

func TestRuleWithoutSilenceHasNone(t *testing.T) {
	s := silence_server.New(t, constant.FixtureNarrowedSilences)
	exists, e := alertmanager_tester.New(t, s.URL).SilenceExists(
		t.Context(),
		"Kilo",
	)
	assert.NoError(t, e)
	assert.False(t, exists)
}

func TestSilencedRuleHasSilence(t *testing.T) {
	s := silence_server.New(t, constant.FixtureNarrowedSilences)
	exists, e := alertmanager_tester.New(t, s.URL).SilenceExists(
		t.Context(),
		"Hotel",
	)
	assert.NoError(t, e)
	assert.True(t, exists)
}
