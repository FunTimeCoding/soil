package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/unit/store_tester"
	"testing"
)

func TestDecidedDecisionsStartUnpulsed(t *testing.T) {
	s := store_tester.New(t)
	s.Decided("first?")
	s.Decided("second?")
	assert.Count(t, 2, s.Store.UnpulsedInputs(stringsConstant.LowerAlfa))
}

func TestPulsingBatchEmptiesIt(t *testing.T) {
	s := store_tester.New(t)
	s.Decided("first?")
	s.Decided("second?")
	s.Store.MarkPulsed(stringsConstant.LowerAlfa)
	assert.Count(t, 0, s.Store.UnpulsedInputs(stringsConstant.LowerAlfa))
}

func TestNewInputAfterPulsingTriggersAgain(t *testing.T) {
	s := store_tester.New(t)
	s.Decided("first?")
	s.Store.MarkPulsed(stringsConstant.LowerAlfa)
	s.Decided("second?")
	assert.Count(t, 1, s.Store.UnpulsedInputs(stringsConstant.LowerAlfa))
}

func TestPollingAlsoStopsTrigger(t *testing.T) {
	s := store_tester.New(t)
	s.Decided("first?")
	s.Store.MarkRead(stringsConstant.LowerAlfa)
	assert.Count(t, 0, s.Store.UnpulsedInputs(stringsConstant.LowerAlfa))
}

func TestUndecidedDecisionsNeverTrigger(t *testing.T) {
	s := store_tester.New(t)
	s.Store.PushDecision(
		stringsConstant.LowerAlfa,
		"undecided?",
		"narrow",
		nil,
		nil,
	)
	assert.Count(t, 0, s.Store.UnpulsedInputs(stringsConstant.LowerAlfa))
}
