package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_queue_tester"
	"testing"
	"time"
)

func TestSettledAnswerPulsesItsSessionOnce(t *testing.T) {
	s := decision_queue_tester.New(t)
	s.Seat("session-alfa", "alfa")
	s.Answered("alfa", "which entry rule?")
	s.Advance(constant.BatchQuietWindow + time.Minute)
	assert.Count(t, 0, s.Service.PulseInputs(t.Context()))
	assert.Strings(
		t,
		[]string{"sprout: 1 decisions answered - decision_status has them"},
		s.Pulsed("session-alfa"),
	)
	assert.Count(t, 0, s.Service.PulseInputs(t.Context()))
	assert.Count(t, 1, s.Pulsed("session-alfa"))
}

func TestFreshAnswerHoldsItsBatch(t *testing.T) {
	s := decision_queue_tester.New(t)
	s.Seat("session-alfa", "alfa")
	s.Answered("alfa", "which entry rule?")
	assert.Count(t, 0, s.Service.PulseInputs(t.Context()))
	assert.Count(t, 0, s.Pulsed("session-alfa"))
}

func TestClosedSessionDropsItsBatch(t *testing.T) {
	s := decision_queue_tester.New(t)
	s.Seat("session-alfa", "alfa")
	s.Close("session-alfa")
	s.Answered("alfa", "which entry rule?")
	s.Advance(constant.BatchQuietWindow + time.Minute)
	assert.Count(t, 0, s.Service.PulseInputs(t.Context()))
	assert.Count(t, 0, s.Pulsed("session-alfa"))
}

func TestCallsignWithoutSessionDropsItsBatch(t *testing.T) {
	s := decision_queue_tester.New(t)
	s.Answered("alfa", "which entry rule?")
	s.Advance(constant.BatchQuietWindow + time.Minute)
	assert.Count(t, 0, s.Service.PulseInputs(t.Context()))
}
