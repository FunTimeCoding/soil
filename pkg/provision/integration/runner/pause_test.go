package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/metric/pause_collector"
	"github.com/funtimecoding/soil/pkg/provision/runner"
	"github.com/funtimecoding/soil/pkg/provision/types/runner_option"
	"github.com/funtimecoding/soil/pkg/provision/types/trigger"
	"github.com/funtimecoding/soil/pkg/provision/unit/runner_tester"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"
)

func TestPausedRunnerHoldsItsStartApply(t *testing.T) {
	s := runner_tester.New(t, runner_tester.WithPause("provider jump"))
	held := s.AwaitHeld(1)
	assert.Integer(t, 0, s.ApplyCount())
	assert.String(t, "timer", held[0].TriggerSource)
	assert.String(t, "apply loop paused: provider jump", held[0].Output)
}

func TestPausedRunnerLetsManualTriggerThrough(t *testing.T) {
	s := runner_tester.New(t, runner_tester.WithPause("provider jump"))
	s.AwaitHeld(1)
	s.Trigger(trigger.Request{})
	s.AwaitApply(1)
	assert.String(t, "manual", s.LastApply().TriggerSource)
}

func TestPausedRunnerHoldsDownstreamTrigger(t *testing.T) {
	s := runner_tester.New(t, runner_tester.WithPause("provider jump"))
	s.AwaitHeld(1)
	response := make(chan *trigger.Result, 1)
	s.Trigger(trigger.Request{Downstream: true, Response: response})
	result := <-response
	assert.True(t, unavailable.Is(result.Error))
	assert.Integer(t, 0, s.ApplyCount())
	held := s.AwaitHeld(2)
	assert.String(t, "downstream", held[0].TriggerSource)
}

func TestResumedRunnerAppliesDownstreamTrigger(t *testing.T) {
	s := runner_tester.New(t, runner_tester.WithPause("provider jump"))
	s.AwaitHeld(1)
	assert.NoError(t, s.Runner.Resume(t.Context()))
	assert.Nil(t, s.Runner.Paused())
	s.AwaitApply(1)
	s.Trigger(trigger.Request{Downstream: true})
	s.AwaitApply(2)
	assert.String(t, "downstream", s.LastApply().TriggerSource)
}

func TestExpiredPauseLiftsItself(t *testing.T) {
	s := runner_tester.New(t, runner_tester.WithPause("provider jump"))
	s.AwaitHeld(1)
	soon := time.Now().Add(100 * time.Millisecond)
	_, e := s.Runner.Pause(t.Context(), "provider jump", &soon)
	assert.NoError(t, e)
	time.Sleep(200 * time.Millisecond)
	s.Trigger(trigger.Request{Downstream: true})
	s.AwaitApply(1)
	assert.Nil(t, s.Runner.Paused())
}

func TestPauseNeedsReason(t *testing.T) {
	s := runner_tester.New(t, runner_tester.WithPause("provider jump"))
	s.AwaitHeld(1)
	_, e := s.Runner.Pause(t.Context(), " ", nil)
	assert.True(t, validation.Is(e))
}

func TestRunnerWithoutPauseStoreRefusesPause(t *testing.T) {
	r := runner.New(
		runner_option.Option{},
		logger.New(context.Background()),
		memory.New(),
	)
	defer r.Close()
	_, e := r.Pause(t.Context(), "provider jump", nil)
	assert.True(t, unavailable.Is(e))
}

func TestResumeAppliesRightAway(t *testing.T) {
	s := runner_tester.New(t, runner_tester.WithPause("provider jump"))
	s.AwaitHeld(1)
	assert.NoError(t, s.Runner.Resume(t.Context()))
	s.AwaitApply(1)
	assert.String(t, "timer", s.LastApply().TriggerSource)
}

func TestPauseEndsWithinDay(t *testing.T) {
	s := runner_tester.New(t, runner_tester.WithPause("provider jump"))
	s.AwaitHeld(1)
	past := time.Now().Add(-time.Minute)
	_, e := s.Runner.Pause(t.Context(), "provider jump", &past)
	assert.True(t, validation.Is(e))
	far := time.Now().Add(25 * time.Hour)
	_, f := s.Runner.Pause(t.Context(), "provider jump", &far)
	assert.True(t, validation.Is(f))
}

func TestPauseCollectorReadsPause(t *testing.T) {
	s := runner_tester.New(t, runner_tester.WithPause("provider jump"))
	s.AwaitHeld(1)
	r := prometheus.NewRegistry()
	r.MustRegister(pause_collector.New(s.Runner))
	o := metric_tester.New(t)
	none := map[string]string{}
	assert.Float(t, 1, o.Sample(r, constant.PausedMetric, none))
	assert.True(t, o.Sample(r, constant.PauseStartMetric, none) > 0)
	assert.Float(t, -1, o.Sample(r, constant.PauseEndMetric, none))
	end := time.Now().Add(time.Hour)
	_, e := s.Runner.Pause(t.Context(), "provider jump", &end)
	assert.NoError(t, e)
	assert.Float(
		t,
		float64(end.Unix()),
		o.Sample(r, constant.PauseEndMetric, none),
	)
	assert.NoError(t, s.Runner.Resume(t.Context()))
	assert.Float(t, 0, o.Sample(r, constant.PausedMetric, none))
	assert.Float(t, -1, o.Sample(r, constant.PauseStartMetric, none))
}
