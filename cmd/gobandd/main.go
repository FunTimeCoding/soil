package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gobandd"
	gobanddConstant "github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/option"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/band_instance"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/client"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gobanddConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gobanddConstant.Identity)
			a.Web()
			a.Inventory()
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.Inventory = inventory.Load[band_instance.Instance](
				a.GetString(argumentConstant.Inventory),
			)

			if environment.Exists(gonetboxdConstant.PowerIntentEnvironment) {
				o.Netbox = func() face.Client { return client.NewEnvironment() }
			}

			gobandd.Run(x, o, s)
		},
	)
}
