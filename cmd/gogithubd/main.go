package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gogithubd"
	gogithubdConstant "github.com/funtimecoding/soil/pkg/tool/gogithubd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogithubd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gogithubdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gogithubdConstant.Identity)
			a.Metric()
			a.Boolean(argumentConstant.Verbose, false, "Verbose output")
			a.String(
				argumentConstant.Owner,
				environment.Optional(gogithubdConstant.OwnerEnvironment),
				"GitHub owner",
			)
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Owner = a.GetString(argumentConstant.Owner)
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)
			gogithubd.Run(x, o, s)
		},
	)
}
