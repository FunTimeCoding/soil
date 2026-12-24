package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_store_tester"
	"testing"
)

func TestClearUnknownDecisionIsNotFound(t *testing.T) {
	s := decision_store_tester.New(t)
	assert.True(
		t,
		not_found.Is(s.Store.ClearDecision(t.Context(), 999, "done", "")),
	)
}

func TestTurnOnUnknownDecisionIsNotFound(t *testing.T) {
	s := decision_store_tester.New(t)
	_, e := s.Store.AddDecisionTurn(
		t.Context(),
		999,
		constant.AuthorSession,
		"still there?",
	)
	assert.True(t, not_found.Is(e))
}
