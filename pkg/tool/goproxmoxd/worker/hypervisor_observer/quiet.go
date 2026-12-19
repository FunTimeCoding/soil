package hypervisor_observer

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func (o *Observer) quiet(
	hypervisor string,
	e error,
) bool {
	if connection.Classify(e) != nil || unavailable.Is(e) ||
		!classify.Reportable(e) {
		o.logger.Plain("poll hypervisor %s: %v", hypervisor, e)

		return true
	}

	return false
}
