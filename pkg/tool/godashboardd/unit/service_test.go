package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/unit/service_tester"
	"testing"
	"time"
)

func TestClickOnBoardLabelIsCounted(t *testing.T) {
	v := service_tester.New(t).Service()
	assert.NoError(t, v.Click(t.Context(), "Grafana"))
	assert.True(t, validation.Is(v.Click(t.Context(), "Invented")))
	summaries, e := v.Summaries(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, summaries)
	assert.String(t, "Grafana", summaries[0].Label)
}

func TestClickSummaryCarriesClickTime(t *testing.T) {
	v := service_tester.New(t).Service()
	before := time.Now().Add(-time.Second)
	assert.NoError(t, v.Click(t.Context(), "Grafana"))
	summaries, e := v.Summaries(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, summaries)
	assert.True(t, summaries[0].Last.After(before))
}
