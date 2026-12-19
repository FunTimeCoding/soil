package observer_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/worker/hypervisor_observer"
	"time"
)

func (o *Tester) Observer() *hypervisor_observer.Observer {
	o.t.Helper()

	if o.observer != nil {
		return o.observer
	}

	o.observer = hypervisor_observer.New(
		o.Service().Refresh,
		time.Minute,
		logger.New(o.t.Context()),
		o.Reporter,
	)
	o.Registry.MustRegister(o.observer)
	o.t.Cleanup(o.observer.Close)

	return o.observer
}
