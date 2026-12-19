package mock_system

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
)

func (s *System) Stream(
	context.Context,
	...string,
) face.Stream {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.stream
}
