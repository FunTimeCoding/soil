package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_queue_tester"
	"strings"
	"testing"
)

func TestPushRejectsPromptOverLimit(t *testing.T) {
	s := decision_queue_tester.New(t)
	_, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		strings.Repeat("x", constant.MaximumTurnLength+1),
		"narrow",
		nil,
		nil,
	)
	assert.True(t, validation.Is(e))
}

func TestPushAcceptsPromptAtLimit(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		strings.Repeat("x", constant.MaximumTurnLength),
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	assert.NotNil(t, d)
}

func TestPushRejectsMissingDefaultAction(t *testing.T) {
	s := decision_queue_tester.New(t)
	_, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"",
		nil,
		nil,
	)
	assert.True(t, validation.Is(e))
}

func TestRejectedPushIsNotStored(t *testing.T) {
	s := decision_queue_tester.New(t)
	_, e := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"",
		nil,
		nil,
	)
	assert.Error(t, e)
	assert.Count(t, 0, s.Decisions(stringsConstant.LowerAlfa))
}

func TestTurnRejectsContentOverLimit(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, f := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, f)
	_, e := s.Service.AddTurn(
		t.Context(),
		d.Identifier,
		constant.AuthorSession,
		strings.Repeat("x", constant.MaximumTurnLength+1),
	)
	assert.True(t, validation.Is(e))
}

func TestSessionTurnsStopAtLimit(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, f := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, f)

	for range constant.MaximumTurnCount {
		_, e := s.Service.AddTurn(
			t.Context(),
			d.Identifier,
			constant.AuthorSession,
			"narrowing",
		)
		assert.NoError(t, e)
	}

	_, e := s.Service.AddTurn(
		t.Context(),
		d.Identifier,
		constant.AuthorSession,
		"one more",
	)
	assert.True(t, conflict.Is(e))
}

func TestUserTurnsAreNotCapped(t *testing.T) {
	s := decision_queue_tester.New(t)
	d, f := s.Service.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, f)

	for range constant.MaximumTurnCount + 2 {
		_, e := s.Service.AddTurn(
			t.Context(),
			d.Identifier,
			constant.AuthorUser,
			"go on",
		)
		assert.NoError(t, e)
	}

	assert.Count(t, 5, s.Decisions(stringsConstant.LowerAlfa)[0].Turns)
}
