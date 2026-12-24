package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
	"time"
)

func TestStampTurnEndRecordsBoundary(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	assert.Nil(t, s.GetSession("session-1").LastTurnEndTime)
	assert.NoError(
		t,
		s.Store.StampTurnEnd(t.Context(), "session-1", time.Now()),
	)
	assert.NotNil(t, s.GetSession("session-1").LastTurnEndTime)
}

func TestTurnEndBeforePromptMeansWorking(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	base := time.Now()
	assert.NoError(t, s.Store.StampTurnEnd(t.Context(), "session-1", base))
	assert.NoError(
		t,
		s.Store.StampPrompt(t.Context(), "session-1", base.Add(time.Minute)),
	)
	r := s.GetSession("session-1")
	assert.True(t, r.LastPromptTime.After(*r.LastTurnEndTime))
}

func TestTurnEndAfterPromptMeansIdle(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	base := time.Now()
	assert.NoError(t, s.Store.StampPrompt(t.Context(), "session-1", base))
	assert.NoError(
		t,
		s.Store.StampTurnEnd(t.Context(), "session-1", base.Add(time.Minute)),
	)
	r := s.GetSession("session-1")
	assert.True(t, r.LastTurnEndTime.After(*r.LastPromptTime))
}
