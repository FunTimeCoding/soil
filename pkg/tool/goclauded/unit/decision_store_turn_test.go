package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_store_tester"
	"testing"
)

func TestTurnsKeepTheirOrder(t *testing.T) {
	s := decision_store_tester.New(t)
	d := s.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	s.AddTurn(d.Identifier, constant.AuthorSession, "narrowing it")
	s.AddTurn(d.Identifier, constant.AuthorUser, "go on")
	turns := s.Decisions(stringsConstant.LowerAlfa)[0].Turns
	assert.Count(t, 2, turns)
	assert.String(t, "narrowing it", turns[0].Content)
	assert.String(t, "go on", turns[1].Content)
}

func TestTurnCountCountsOneAuthor(t *testing.T) {
	s := decision_store_tester.New(t)
	d := s.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	s.AddTurn(d.Identifier, constant.AuthorSession, "narrowing it")
	s.AddTurn(d.Identifier, constant.AuthorUser, "go on")
	s.AddTurn(d.Identifier, constant.AuthorSession, "understood")
	assert.Integer(
		t,
		int64(2),
		s.TurnCount(d.Identifier, constant.AuthorSession),
	)
}
