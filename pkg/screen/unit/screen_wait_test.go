package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/screen"
	"testing"
	"time"
)

func TestWaitForShownMatch(t *testing.T) {
	s := screen.New(1, 10)
	_, e := s.Write([]byte("login:"))
	assert.FatalOnError(t, e)
	assert.FatalOnError(
		t,
		s.WaitFor(
			func(l []string) bool { return l[0] == "login:" },
			time.Second,
		),
	)
}

func TestWaitForLaterOutput(t *testing.T) {
	s := screen.New(1, 10)
	waited := make(chan error, 1)
	go func() {
		waited <- s.WaitFor(
			func(l []string) bool { return l[0] == "login:" },
			time.Minute,
		)
	}()
	time.Sleep(20 * time.Millisecond)
	_, e := s.Write([]byte("login:"))
	assert.FatalOnError(t, e)

	select {
	case f := <-waited:
		assert.FatalOnError(t, f)
	case <-time.After(5 * time.Second):
		t.Fatal("output did not end the wait")
	}
}

func TestWaitForTimeout(t *testing.T) {
	s := screen.New(1, 10)
	waited := make(chan error, 1)
	go func() {
		waited <- s.WaitFor(
			func(l []string) bool { return l[0] == "login:" },
			20*time.Millisecond,
		)
	}()

	select {
	case e := <-waited:
		assert.True(t, timeout.Is(e))
	case <-time.After(5 * time.Second):
		t.Fatal("wait did not end at its limit")
	}
}
