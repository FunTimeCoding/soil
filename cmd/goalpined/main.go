package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goalpined"
	goalpinedConstant "github.com/funtimecoding/soil/pkg/tool/goalpined/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalpined/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			i := instrument.New(x, goalpinedConstant.Identity)
			defer func() { i.Flush(recover()) }()
			a := argument.NewInstance(goalpinedConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.SignatureKey = environment.Required(
				goalpinedConstant.SignatureKeyEnvironment,
			)
			goalpined.Run(x, o, i)
		},
	)
}
