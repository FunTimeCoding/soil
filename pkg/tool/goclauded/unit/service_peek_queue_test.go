package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestPeekQueueDoesNotConsume(t *testing.T) {
	s := service_tester.New(t)
	r := s.Check("session-1")
	r2 := s.Store.EnsureSession("session-2")
	s.Send(r2.Callsign, r.Callsign, "hello")
	peeked, e := s.Message.PeekQueue(t.Context(), "session-1", "")
	assert.NoError(t, e)
	messages := delivery_tester.KindEntries(peeked, constant.QueueMessage)
	assert.Count(t, 1, messages)
	drained := s.Check("session-1")
	drainedMessages := delivery_tester.KindEntries(
		drained.Entries,
		constant.QueueMessage,
	)
	assert.Count(t, 1, drainedMessages)
}

func TestPeekQueueEmpty(t *testing.T) {
	s := service_tester.New(t)
	s.Check("session-1")
	peeked, e := s.Message.PeekQueue(t.Context(), "session-1", "")
	assert.NoError(t, e)
	assert.Count(t, 0, peeked)
}
