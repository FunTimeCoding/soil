package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd"
	goprocessdConstant "github.com/funtimecoding/soil/pkg/tool/goprocessd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goprocessdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goprocessdConstant.Identity)
			a.String(argumentConstant.File, "Procfile", "Path to Procfile")
			a.String("envrc", ".envrc", "Path to .envrc file")
			a.Web()
			a.OptionalMetric()
			a.Parse()
			a.NoPositionals(
				"goprocessd is the daemon and takes no commands - control a running daemon with: goprocess run <command>",
			)
			o := option.New()
			work := system.WorkDirectory()
			o.ProcfilePath = system.ResolvePath(
				work,
				a.GetString(argumentConstant.File),
			)
			o.EnvrcPath = system.ResolvePath(work, a.GetString("envrc"))
			o.Home = system.Home()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			goprocessd.Run(x, o, s)
		},
	)
}
