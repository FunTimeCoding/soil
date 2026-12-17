package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	atlassianConstant "github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand"
	goatlassiandConstant "github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goatlassiandConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goatlassiandConstant.Identity)
			a.Web()
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.Project = environment.Slice(
				atlassianConstant.JiraDefaultProjectKeyEnvironment,
			)
			goatlassiand.Run(x, o, s)
		},
	)
}
