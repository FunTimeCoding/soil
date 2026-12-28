package daemon

import "github.com/funtimecoding/soil/pkg/face"

func (d *Daemon) Workers() []face.Worker {
	var result []face.Worker

	for _, g := range d.guards {
		result = append(result, g)
	}

	result = append(result, d.reaper)

	if d.lock != nil {
		result = append(result, d.lock)
	}

	return append(result, d.success, d.runner)
}
