package screen

import (
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"time"
)

func (s *Screen) WaitForRepaint(limit time.Duration) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.wait(func() bool { return s.drawnRows() == s.rows }, limit) {
		return timeout.Format(
			"screen not repainted within %s: %d of %d rows drawn",
			limit,
			s.drawnRows(),
			s.rows,
		)
	}

	return nil
}
