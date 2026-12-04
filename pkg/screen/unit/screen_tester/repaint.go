package screen_tester

import (
	"github.com/funtimecoding/soil/pkg/screen"
	"time"
)

func (t *Tester) Repaint(
	s *screen.Screen,
	limit time.Duration,
) error {
	t.t.Helper()
	waited := make(chan error, 1)
	go func() { waited <- s.WaitForRepaint(limit) }()

	select {
	case e := <-waited:
		return e
	case <-time.After(5 * time.Second):
		t.t.Fatal("repaint wait did not end at its limit")

		return nil
	}
}
