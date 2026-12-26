package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_scheduler"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/turn_tester"
	"testing"
	"time"
)

func TestTurnIsImmediateWhenIdle(t *testing.T) {
	s := turn_scheduler.New(time.Second)
	g, e := s.Take(t.Context(), "alfa")
	assert.NoError(t, e)
	assert.Integer(t, 0, g.Ahead)
	g.Release()
}

func TestTurnsRotateBetweenSessions(t *testing.T) {
	s := turn_scheduler.New(time.Minute)
	holder, e := s.Take(t.Context(), "charlie")
	assert.NoError(t, e)
	granted := make(chan string, 3)
	turn_tester.New(t).Queue(s, "alfa", "alfa one", granted)
	turn_tester.New(t).Queue(s, "alfa", "alfa two", granted)
	turn_tester.New(t).Queue(s, "bravo", "bravo one", granted)
	holder.Release()
	var order []string

	for range 3 {
		order = append(order, <-granted)
	}

	assert.Strings(t, []string{"alfa one", "bravo one", "alfa two"}, order)
}

func TestBoundedWaitAnswersBusy(t *testing.T) {
	s := turn_scheduler.New(10 * time.Millisecond)
	holder, e := s.Take(t.Context(), "alfa")
	assert.NoError(t, e)
	defer holder.Release()
	_, f := s.Take(t.Context(), "bravo")
	assert.String(t, "busy, 1 calls ahead", f.Error())
	assert.Integer(t, 0, s.Waiting())
}

func TestCancelledWaiterLeavesQueue(t *testing.T) {
	s := turn_scheduler.New(time.Minute)
	holder, e := s.Take(t.Context(), "alfa")
	assert.NoError(t, e)
	x, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, f := s.Take(x, "bravo")
		done <- f
	}()
	turn_tester.New(t).Wait(s, 1)
	cancel()
	assert.String(t, "context canceled", (<-done).Error())
	assert.Integer(t, 0, s.Waiting())
	holder.Release()
	g, f := s.Take(t.Context(), "charlie")
	assert.NoError(t, f)
	assert.Integer(t, 0, g.Ahead)
	g.Release()
}
