package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gografanad"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/catalog"
	gografanadConstant "github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/option"
)

func main() {
	s := instrument.New(gografanadConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gografanadConstant.Identity)
	a.Web()
	a.Metric()
	a.String(
		gografanadConstant.DirectoryArgument,
		environment.Fallback(gografanadConstant.DirectoryEnvironment, ""),
		gografanadConstant.DirectoryUsage,
	)
	a.Parse()
	o := option.New()
	o.Read(a)
	o.Metric.Address = a.MetricAddress()
	o.Dashboards = catalog.Load(
		system.ResolvePath(
			system.WorkDirectory(),
			a.GetString(gografanadConstant.DirectoryArgument),
		),
	)
	gografanad.Run(o, s)
}
