package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/embed"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd"
	goquerydConstant "github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goquerydConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goquerydConstant.Identity)
			a.Web()
			a.Metric()
			a.Lite()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.EmbedTarget = environment.Required(
				generativeConstant.EmbedTargetEnvironment,
			)
			o.EmbedModel = embed.ModelEnvironment()
			goqueryd.Run(x, o, s)
		},
	)
}
