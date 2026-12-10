package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
	"time"
)

func TestQueryAnswersFromNamedInstance(t *testing.T) {
	s := metric_tester.RefusingBravo(t)
	_, e := s.Query(t.Context(), "alfa", "up")
	assert.FatalOnError(t, e)
	_, f := s.Query(t.Context(), "bravo", "up")
	assert.True(t, validation.Is(f))
}

func TestQueryRangeAnswersFromNamedInstance(t *testing.T) {
	s := metric_tester.RefusingBravo(t)
	_, e := s.QueryRange(t.Context(), "alfa", "up", "1h", "", time.Minute)
	assert.FatalOnError(t, e)
	_, f := s.QueryRange(t.Context(), "bravo", "up", "1h", "", time.Minute)
	assert.True(t, validation.Is(f))
}

func TestLabelNamesAnswersFromNamedInstance(t *testing.T) {
	s := metric_tester.RefusingBravo(t)
	_, e := s.LabelNames(t.Context(), "alfa", nil, time.Hour)
	assert.FatalOnError(t, e)
	_, f := s.LabelNames(t.Context(), "bravo", nil, time.Hour)
	assert.True(t, validation.Is(f))
}

func TestLabelValuesAnswersFromNamedInstance(t *testing.T) {
	s := metric_tester.RefusingBravo(t)
	job := string(prometheusConstant.JobLabel)
	_, e := s.LabelValues(t.Context(), "alfa", job, nil, time.Hour)
	assert.FatalOnError(t, e)
	_, f := s.LabelValues(t.Context(), "bravo", job, nil, time.Hour)
	assert.True(t, validation.Is(f))
}

func TestRulesAnswersFromNamedInstance(t *testing.T) {
	s := metric_tester.RefusingBravo(t)
	_, e := s.Rules(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	_, f := s.Rules(t.Context(), "bravo")
	assert.True(t, validation.Is(f))
}

func TestSeriesAnswersFromNamedInstance(t *testing.T) {
	s := metric_tester.RefusingBravo(t)
	_, e := s.Series(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	_, f := s.Series(t.Context(), "bravo")
	assert.True(t, validation.Is(f))
}

func TestUnreachableInstanceFailsFastWithoutBeingAskedAgain(t *testing.T) {
	o := metric_tester.New(t)
	o.Alfa().Failure = outage_tester.RefusedDial()
	s := o.Service()
	_, e := s.Query(t.Context(), "alfa", "up")
	assert.True(t, unavailable.Is(e))
	o.Alfa().Failure = nil
	_, f := s.Query(t.Context(), "alfa", "up")
	assert.True(t, unavailable.Is(f))
	assert.StringContains(t, "prometheus:alfa unreachable since", f.Error())
}

func TestOneUnreachableInstanceLeavesOthersAnswering(t *testing.T) {
	o := metric_tester.New(t, metric_tester.WithInstances("alfa", "bravo"))
	o.Alfa().Failure = outage_tester.RefusedDial()
	s := o.Service()
	_, e := s.Query(t.Context(), "alfa", "up")
	assert.True(t, unavailable.Is(e))
	_, f := s.Query(t.Context(), "bravo", "up")
	assert.FatalOnError(t, f)
}
