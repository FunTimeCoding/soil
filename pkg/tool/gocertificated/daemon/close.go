package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/relational"
)

func (d *Daemon) Close() {
	if d.atlas != nil {
		d.endpoints.Close()
		d.atlasGuard.Close()
		d.atlas.Close()
	}

	if d.vault != nil {
		d.reconciler.Close()
		d.vaultGuard.Close()
		d.vault.Close()
	}

	d.observer.Close()
	d.modelContext.Close()

	if d.forge != nil {
		d.forgeGuard.Close()

		if c, okay := d.forge.(face.Closer); okay {
			c.Close()
		}
	}

	relational.CloseMapper(d.database)
}
