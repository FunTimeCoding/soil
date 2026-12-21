package daemon

import "github.com/funtimecoding/soil/pkg/face"

func (d *Daemon) Workers() []face.Worker {
	result := []face.Worker{d.client, d.guard}

	if d.credential != nil {
		result = append(result, d.credentialGuard, d.messages)
	}

	return append(result, d.blanks, d.sweeper, d.watcher)
}
