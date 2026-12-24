package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_store_tester"
	"testing"
)

func TestDecidedDecisionsStartUnpulsed(t *testing.T) {
	s := decision_store_tester.New(t)
	s.Decided("first?")
	s.Decided("second?")
	assert.Count(t, 2, s.UnpulsedInputs(stringsConstant.LowerAlfa))
}

func TestPulsingBatchEmptiesIt(t *testing.T) {
	s := decision_store_tester.New(t)
	s.Decided("first?")
	s.Decided("second?")
	s.MarkPulsed(stringsConstant.LowerAlfa)
	assert.Count(t, 0, s.UnpulsedInputs(stringsConstant.LowerAlfa))
}

func TestNewInputAfterPulsingTriggersAgain(t *testing.T) {
	s := decision_store_tester.New(t)
	s.Decided("first?")
	s.MarkPulsed(stringsConstant.LowerAlfa)
	s.Decided("second?")
	assert.Count(t, 1, s.UnpulsedInputs(stringsConstant.LowerAlfa))
}

func TestUndecidedDecisionsNeverTrigger(t *testing.T) {
	s := decision_store_tester.New(t)
	s.PushDecision(stringsConstant.LowerAlfa, "undecided?", "narrow", nil, nil)
	assert.Count(t, 0, s.UnpulsedInputs(stringsConstant.LowerAlfa))
}
