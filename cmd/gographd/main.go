package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/gographd"
	gographdConstant "github.com/funtimecoding/soil/pkg/tool/gographd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gographd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gographdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gographdConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			gographd.Run(x, o, s)
		},
	)
}
