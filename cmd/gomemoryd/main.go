package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd"
	gomemorydConstant "github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gomemorydConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gomemorydConstant.Identity)
			a.Web()
			a.OptionalMetric()
			a.Lite()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.HiddenTag = environment.Fallback(
				gomemorydConstant.HiddenTagEnvironment,
				"",
			)
			o.ReferenceRoot = environment.Fallback(
				gomemorydConstant.ReferenceRootEnvironment,
				"",
			)
			o.Home = system.Home()
			gomemoryd.Run(x, o, s)
		},
	)
}
