package forward_supervisor

import (
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/port_forward"
	"sync"
)

type Supervisor struct {
	mutex    sync.Mutex
	forwards map[string]*port_forward.Forward
	running  sync.WaitGroup
}
