package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/unit/firefox_tester"
	"strings"
	"testing"
	"time"
)

func TestCancelledCallerStopsWaitingForExtension(t *testing.T) {
	c, s := firefox_tester.New(t).Bridge()
	e := firefox_tester.New(t).Connected(c, s.URL)
	e.Withhold("list_tabs")
	x, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	ended := make(chan error, 1)
	go func() {
		_, f := c.Tabs(x)
		ended <- f
	}()

	select {
	case f := <-ended:
		assert.ErrorIs(t, f, context.DeadlineExceeded)
	case <-time.After(time.Second):
		t.Fatal("Tabs outlived its caller")
	}
}

func TestCancelledCallerLeavesConnectionUsable(t *testing.T) {
	c, s := firefox_tester.New(t).Bridge()
	e := firefox_tester.New(t).Connected(c, s.URL)
	e.Answer("list_tabs", []any{})
	e.Pause()
	_, f := c.Tabs(t.Context())
	assert.NoError(t, f)
	x, cancel := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() {
		_, e := c.Evaluate(x, 1, strings.Repeat("a", 32<<20))
		ended <- e
	}()
	time.Sleep(200 * time.Millisecond)
	cancel()
	time.Sleep(100 * time.Millisecond)
	e.Resume()
	assert.ErrorIs(t, <-ended, context.Canceled)
	_, g := c.Tabs(t.Context())
	assert.NoError(t, g)
}

func TestCancelledCallerSendsNothing(t *testing.T) {
	c, s := firefox_tester.New(t).Bridge()
	e := firefox_tester.New(t).Connected(c, s.URL)
	e.Answer("list_tabs", []any{})
	before := e.Received()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, f := c.Tabs(x)
	assert.ErrorIs(t, f, context.Canceled)
	_, g := c.Tabs(t.Context())
	assert.NoError(t, g)
	assert.Integer(t, before+1, e.Received())
}
