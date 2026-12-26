package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed"
	gosublimedConstant "github.com/funtimecoding/soil/pkg/tool/gosublimed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gosublimedConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gosublimedConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			gosublimed.Run(x, o, s)
		},
	)
}
