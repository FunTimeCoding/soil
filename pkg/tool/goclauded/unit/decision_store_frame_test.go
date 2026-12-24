package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_store_tester"
	"testing"
)

func TestPushedDecisionCarriesItsFrames(t *testing.T) {
	s := decision_store_tester.New(t)
	s.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		[]string{"handoff", "counting"},
	)
	assert.Count(t, 2, s.Decisions(stringsConstant.LowerAlfa)[0].Frames)
}

func TestTwoDecisionsShareOneFrameRow(t *testing.T) {
	s := decision_store_tester.New(t)
	s.PushDecision(
		stringsConstant.LowerAlfa,
		"first?",
		"narrow",
		nil,
		[]string{"handoff"},
	)
	s.PushDecision(
		stringsConstant.LowerAlfa,
		"second?",
		"narrow",
		nil,
		[]string{"handoff"},
	)
	assert.Count(t, 1, s.Frames(stringsConstant.LowerAlfa))
}

func TestFramesAreScopedToTheirSession(t *testing.T) {
	s := decision_store_tester.New(t)
	s.PushDecision(
		stringsConstant.LowerAlfa,
		"mine?",
		"narrow",
		nil,
		[]string{"handoff"},
	)
	s.PushDecision(
		stringsConstant.LowerBravo,
		"theirs?",
		"narrow",
		nil,
		[]string{"handoff"},
	)
	assert.Count(t, 1, s.Frames(stringsConstant.LowerAlfa))
}

func TestOpenDecisionsExcludeDecided(t *testing.T) {
	s := decision_store_tester.New(t)
	first := s.PushDecision(
		stringsConstant.LowerAlfa,
		"first?",
		"narrow",
		nil,
		[]string{"handoff"},
	)
	s.PushDecision(
		stringsConstant.LowerAlfa,
		"second?",
		"narrow",
		nil,
		[]string{"handoff"},
	)
	frames := s.Frames(stringsConstant.LowerAlfa)
	assert.Count(t, 2, s.OpenDecisions(frames[0].Identifier))
	s.Decide(
		first.Identifier,
		constant.InputKindOther,
		constant.InputChannelQueue,
		"neither",
	)
	assert.Count(t, 1, s.OpenDecisions(frames[0].Identifier))
}

func TestOpenDecisionsExcludeClearedByDefault(t *testing.T) {
	s := decision_store_tester.New(t)
	d := s.PushDecision(
		stringsConstant.LowerAlfa,
		"first?",
		"narrow",
		nil,
		[]string{"handoff"},
	)
	frames := s.Frames(stringsConstant.LowerAlfa)
	s.Clear(d.Identifier, "went narrow", "")
	assert.Count(t, 0, s.OpenDecisions(frames[0].Identifier))
}
