package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gosourced"
	gosourcedConstant "github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/option"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gosourcedConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gosourcedConstant.Identity)
			a.Web()
			a.OptionalMetric()
			home := system.Home()
			a.String(
				argumentConstant.Inventory,
				inventory.DefaultPath(home),
				"Inventory file path",
			)
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.IndexDirectory = index.DefaultDirectory(home)
			o.Inventory = inventory.Load(
				a.GetString(argumentConstant.Inventory),
			)
			gosourced.Run(x, o, s)
		},
	)
}
