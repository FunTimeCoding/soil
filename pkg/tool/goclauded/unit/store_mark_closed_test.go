package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestMarkClosed(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	assert.Nil(t, s.GetSession("session-1").CloseTime)
	assert.NoError(
		t,
		s.Store.MarkClosed(t.Context(), "session-1", "prompt_input_exit"),
	)
	r := s.GetSession("session-1")
	assert.NotNil(t, r.CloseTime)
	assert.String(t, "prompt_input_exit", r.ClosedReason)
}

func TestActivityClearsClosedMark(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	assert.NoError(t, s.Store.MarkClosed(t.Context(), "session-1", "logout"))
	assert.NotNil(t, s.GetSession("session-1").CloseTime)
	s.EnsureSession("session-1")
	r := s.GetSession("session-1")
	assert.Nil(t, r.CloseTime)
	assert.String(t, "", r.ClosedReason)
}
