package screen

import (
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"time"
)

func (s *Screen) WaitFor(
	match func([]string) bool,
	limit time.Duration,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.wait(func() bool { return match(s.rendered()) }, limit) {
		return timeout.Format("screen did not match within %s", limit)
	}

	return nil
}
