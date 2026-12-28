package goarcdpsd

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/lifecycle/server"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/option"
)

func Run(
	x context.Context,
	o *option.Arcdps,
	i face.Instrument,
) {
	r := i.Reporter()
	l := i.Logger()
	d := daemon.New(o, l, r)
	defer d.Close()
	w := d.Workers()
	c := lifecycle.New(l)
	c.WithWorkers(w...)

	if o.Metric.Address != "" {
		m := metric.New()
		m.Workers(w)
		c.WithServer(server.New(constant.Identity, &o.Metric, r, m.Mount))
	}

	c.Serve(x)
}
