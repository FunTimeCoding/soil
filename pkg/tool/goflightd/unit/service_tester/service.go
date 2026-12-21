package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/external/bluetooth_profiler"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/external/log_stream"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/external/wireless_diagnostics"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/option"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/service"
)

func (o *Tester) Service() *service.Service {
	o.t.Helper()

	if o.service != nil {
		return o.service
	}

	p := option.New()
	l := logger.New(o.t.Context())
	o.service = service.New(
		o.Store,
		l,
		p.Retention,
		p.Clock,
		bluetooth_profiler.New(o.System.Run),
		wireless_diagnostics.New(o.System.Run),
		log_stream.New(o.System.Stream, p.Predicate, p.Clock, l),
	)

	return o.service
}
