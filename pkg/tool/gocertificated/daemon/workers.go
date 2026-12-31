package daemon

import "github.com/funtimecoding/soil/pkg/face"

func (d *Daemon) Workers() []face.Worker {
	var result []face.Worker

	if d.forge != nil {
		result = append(result, d.forgeGuard)
	}

	if d.atlas != nil {
		result = append(result, d.atlasGuard)
	}

	if d.vault != nil {
		result = append(result, d.vaultGuard)
	}

	result = append(result, d.observer)

	if d.atlas != nil {
		result = append(result, d.endpoints)
	}

	if d.vault != nil {
		result = append(result, d.reconciler)
	}

	return result
}
