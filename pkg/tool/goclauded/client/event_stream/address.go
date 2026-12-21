package event_stream

import "github.com/funtimecoding/soil/pkg/web/locator"

func (s *Stream) Address() string {
	return locator.NewOrigin(s.locator).Address()
}
