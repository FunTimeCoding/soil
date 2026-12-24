package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_queue_tester"
	"testing"
)

func TestClearWithHeardRecordsConversationInput(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	s.Clear(d.Identifier, "going narrow", "keep it narrow, said in passing")
	r := s.Decisions(stringsConstant.LowerAlfa)[0]
	assert.String(t, "decided", string(r.State))
	assert.String(t, "keep it narrow, said in passing", r.Input)
}

func TestConversationInputIsMarkedAsSuch(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	s.Clear(d.Identifier, "going narrow", "keep it narrow, said in passing")
	assert.String(
		t,
		"conversation",
		string(s.Decisions(stringsConstant.LowerAlfa)[0].InputChannel),
	)
}

func TestConversationInputResolvesAsInputNotDefault(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	s.Clear(d.Identifier, "going narrow", "keep it narrow, said in passing")
	assert.String(
		t,
		"input",
		string(s.Decisions(stringsConstant.LowerAlfa)[0].Resolution),
	)
}

func TestHeardNeverOverwritesQueueInput(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	s.Decide(d.Identifier, constant.InputKindChoice, "wide")
	s.Clear(d.Identifier, "going narrow", "keep it narrow, said in passing")
	r := s.Decisions(stringsConstant.LowerAlfa)[0]
	assert.String(t, "wide", r.Input)
	assert.String(t, "queue", string(r.InputChannel))
}

func TestClearWithoutHeardStillTakesDefault(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	s.Clear(d.Identifier, "went narrow", "")
	r := s.Decisions(stringsConstant.LowerAlfa)[0]
	assert.String(t, "default", string(r.Resolution))
	assert.String(t, "open", string(r.State))
}
