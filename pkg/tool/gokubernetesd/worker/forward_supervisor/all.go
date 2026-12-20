package forward_supervisor

import (
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/port_forward"
	"maps"
	"slices"
)

func (s *Supervisor) All() []*port_forward.Forward {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return slices.Collect(maps.Values(s.forwards))
}
