package gobatteryd

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/option"
)

func Run(
	x context.Context,
	o *option.Exporter,
	i face.Instrument,
) {
	r := i.Reporter()
	l := i.Logger()
	m := metric.New()
	d := daemon.New(o, l, r, m)
	defer d.Close()
	m.Workers(d.Workers())
	c := lifecycle.New(l)
	c.WithWorkers(d.Workers()...)
	c.WithServer(
		server.New(constant.Identity, &o.Metric, r, m.Mount).WithVerbose(
			o.Verbose,
		),
	).Serve(x)
}
