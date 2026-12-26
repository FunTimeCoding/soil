package daemon

import "github.com/funtimecoding/soil/pkg/face"

func (d *Daemon) Workers() []face.Worker {
	if d.atlas == nil {
		return []face.Worker{d.guard, d.observer}
	}

	return []face.Worker{d.guard, d.atlasGuard, d.observer, d.endpoints}
}
