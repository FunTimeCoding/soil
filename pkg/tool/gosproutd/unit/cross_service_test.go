package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/pulse"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/unit/cross_service_tester"
	"testing"
	"time"
)

func TestSettledInputOfLiveSessionIsSent(t *testing.T) {
	s := cross_service_tester.New(t)
	a := s.Goclauded.NewSession()
	a.CheckLive()
	s.DecideOne(stringsConstant.LowerAlfa)
	s.Advance(constant.QuietWindow + time.Minute)
	assert.String(
		t,
		"send",
		string(
			pulse.Decide(
				s.Service.Reading(stringsConstant.LowerAlfa, s.Target(a.UUID)),
				s.Now(),
			),
		),
	)
}

func TestPollingClearsBacklogSoNothingFires(t *testing.T) {
	s := cross_service_tester.New(t)
	a := s.Goclauded.NewSession()
	a.CheckLive()
	s.Goclauded.Store.Advance(time.Minute)
	s.EndTurn(a.UUID)
	s.DecideOne(stringsConstant.LowerAlfa)
	s.Service.MarkRead(stringsConstant.LowerAlfa)
	s.Advance(constant.QuietWindow + time.Minute)
	assert.String(
		t,
		"drop",
		string(
			pulse.Decide(
				s.Service.Reading(stringsConstant.LowerAlfa, s.Target(a.UUID)),
				s.Now(),
			),
		),
	)
}

func TestCoordinatorReportsWorkingAfterPrompt(t *testing.T) {
	s := cross_service_tester.New(t)
	a := s.Goclauded.NewSession()
	a.CheckLive()
	target := s.Target(a.UUID)
	assert.NotNil(t, target.LastPromptTime)
	assert.Nil(t, target.LastTurnEndTime)
}

func TestCoordinatorReportsIdleAfterTurnEnd(t *testing.T) {
	s := cross_service_tester.New(t)
	a := s.Goclauded.NewSession()
	a.CheckLive()
	s.Goclauded.Store.Advance(time.Minute)
	s.EndTurn(a.UUID)
	target := s.Target(a.UUID)
	assert.FatalNotNil(t, target.LastTurnEndTime)
	assert.True(t, target.LastTurnEndTime.After(*target.LastPromptTime))
}

func TestSessionWithoutHookReportsUnknown(t *testing.T) {
	s := cross_service_tester.New(t)
	a := s.Goclauded.NewSession()
	a.CheckLive()
	assert.Nil(t, s.Target(a.UUID).LastTurnEndTime)
}

func TestSproutReachesCoordinator(t *testing.T) {
	s := cross_service_tester.New(t)
	s.Goclauded.NewSession()
	targets, e := s.Coordinator.RecentSessions(t.Context(), 10)
	assert.FatalOnError(t, e)
	assert.True(t, len(targets) > 0)
}

func TestCoordinatorSeesOnlyItsOwnSessions(t *testing.T) {
	s := cross_service_tester.New(t)
	before, e := s.Coordinator.RecentSessions(t.Context(), 10)
	assert.FatalOnError(t, e)
	s.Goclauded.NewSession()
	after, f := s.Coordinator.RecentSessions(t.Context(), 10)
	assert.FatalOnError(t, f)
	assert.Integer(t, len(before)+1, len(after))
}

func TestQueueAndCoordinatorKeepSeparateClocks(t *testing.T) {
	s := cross_service_tester.New(t)
	a := s.Goclauded.NewSession()
	d, e := s.Service.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.FatalOnError(t, e)
	s.Advance(time.Hour)
	s.Service.Decide(d.Identifier, constant.InputKindChoice, "narrow")
	decided := s.Service.Decisions(stringsConstant.LowerAlfa)[0].InputTime
	assert.FatalNotNil(t, decided)
	assert.True(
		t,
		s.Goclauded.Store.GetSession(a.UUID).LastSeen.Before(*decided),
	)
}
