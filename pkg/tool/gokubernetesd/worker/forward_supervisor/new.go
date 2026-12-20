package forward_supervisor

import "github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/port_forward"

func New() *Supervisor {
	return &Supervisor{forwards: map[string]*port_forward.Forward{}}
}
