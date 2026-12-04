package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/screen"
	"github.com/funtimecoding/soil/pkg/screen/unit/screen_tester"
	"testing"
	"time"
)

func TestWaitForRepaintDrawn(t *testing.T) {
	s := screen.New(3, 4)
	_, e := s.Write([]byte("\x1b[2J\x1b[1;1Halfa\x1b[2;1H    \x1b[3;1Hxy"))
	assert.FatalOnError(t, e)
	assert.FatalOnError(t, screen_tester.New(t).Repaint(s, time.Second))
}

func TestWaitForRepaintPartial(t *testing.T) {
	s := screen.New(3, 4)
	_, e := s.Write([]byte("\x1b[2J\x1b[1;1Halfa\x1b[2;1Hbrav"))
	assert.FatalOnError(t, e)
	f := screen_tester.New(t).Repaint(s, 20*time.Millisecond)
	assert.FatalNotNil(t, f)
	assert.True(t, timeout.Is(f))
	assert.String(
		t,
		"screen not repainted within 20ms: 2 of 3 rows drawn",
		f.Error(),
	)
}

func TestWaitForRepaintAfterClear(t *testing.T) {
	s := screen.New(3, 4)
	_, e := s.Write([]byte("\x1b[1;1Halfa\x1b[2;1Hbrav\x1b[3;1Hchar\x1b[2J"))
	assert.FatalOnError(t, e)
	f := screen_tester.New(t).Repaint(s, 20*time.Millisecond)
	assert.FatalNotNil(t, f)
	assert.String(
		t,
		"screen not repainted within 20ms: 0 of 3 rows drawn",
		f.Error(),
	)
}

func TestWaitForRepaintAfterScroll(t *testing.T) {
	s := screen.New(3, 4)
	_, e := s.Write([]byte("\x1b[1;1Halfa\x1b[2;1Hbrav\x1b[3;1Hxy\r\n"))
	assert.FatalOnError(t, e)
	f := screen_tester.New(t).Repaint(s, 20*time.Millisecond)
	assert.FatalNotNil(t, f)
	assert.String(
		t,
		"screen not repainted within 20ms: 2 of 3 rows drawn",
		f.Error(),
	)
}
