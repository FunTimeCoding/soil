package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

func (d *Daemon) promote(l *logger.Logger) func(context.Context) []error {
	return func(x context.Context) []error {
		var result []error

		for _, i := range d.inventory.Instances {
			promoted, e := d.service.Promote(x, i.Name)

			if not_found.Is(e) {
				continue
			}

			if e != nil {
				result = append(result, e)

				continue
			}

			if promoted {
				l.Plain("promote %s: offline -> active", i.Name)
			}
		}

		return result
	}
}
