package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/unit/service_tester"
	"testing"
)

func TestClearWithHeardRecordsConversationInput(t *testing.T) {
	s := service_tester.New(t)
	d, e := s.Service.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.FatalOnError(t, e)
	s.Service.Clear(
		d.Identifier,
		"going narrow",
		"keep it narrow, said in passing",
	)
	r := s.Service.Decisions(stringsConstant.LowerAlfa)[0]
	assert.String(t, "decided", string(r.State))
	assert.String(t, "keep it narrow, said in passing", r.Input)
}

func TestConversationInputIsMarkedAsSuch(t *testing.T) {
	s := service_tester.New(t)
	d, e := s.Service.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.FatalOnError(t, e)
	s.Service.Clear(
		d.Identifier,
		"going narrow",
		"keep it narrow, said in passing",
	)
	assert.String(
		t,
		"conversation",
		string(s.Service.Decisions(stringsConstant.LowerAlfa)[0].InputChannel),
	)
}

func TestConversationInputResolvesAsInputNotDefault(t *testing.T) {
	s := service_tester.New(t)
	d, e := s.Service.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.FatalOnError(t, e)
	s.Service.Clear(
		d.Identifier,
		"going narrow",
		"keep it narrow, said in passing",
	)
	assert.String(
		t,
		"input",
		string(s.Service.Decisions(stringsConstant.LowerAlfa)[0].Resolution),
	)
}

func TestHeardNeverOverwritesQueueInput(t *testing.T) {
	s := service_tester.New(t)
	d, e := s.Service.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.FatalOnError(t, e)
	s.Service.Decide(d.Identifier, constant.InputKindChoice, "wide")
	s.Service.Clear(
		d.Identifier,
		"going narrow",
		"keep it narrow, said in passing",
	)
	r := s.Service.Decisions(stringsConstant.LowerAlfa)[0]
	assert.String(t, "wide", r.Input)
	assert.String(t, "queue", string(r.InputChannel))
}

func TestClearWithoutHeardStillTakesDefault(t *testing.T) {
	s := service_tester.New(t)
	d, e := s.Service.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.FatalOnError(t, e)
	s.Service.Clear(d.Identifier, "went narrow", "")
	r := s.Service.Decisions(stringsConstant.LowerAlfa)[0]
	assert.String(t, "default", string(r.Resolution))
	assert.String(t, "open", string(r.State))
}
