package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd"
	gobatterydConstant "github.com/funtimecoding/soil/pkg/tool/gobatteryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/option"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/nut_instance"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gobatterydConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gobatterydConstant.Identity)
			a.Metric()
			a.Boolean(argumentConstant.Verbose, false, "Verbose output")
			a.Inventory()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Verbose = a.GetBoolean(argumentConstant.Verbose)
			o.Inventory = inventory.Load[nut_instance.Instance](
				a.GetString(argumentConstant.Inventory),
			)
			gobatteryd.Run(x, o, s)
		},
	)
}
