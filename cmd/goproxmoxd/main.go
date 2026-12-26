package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/client"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd"
	goproxmoxdConstant "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/option"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goproxmoxdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goproxmoxdConstant.Identity)
			a.Web()
			a.Metric()
			a.Inventory()
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.Inventory = inventory.Load[proxmox_instance.Instance](
				a.GetString(argumentConstant.Inventory),
			)

			if e := proxmox_instance.ValidateIndexes(o.Inventory); e != nil {
				system.Exitf(1, "%s\n", e)
			}

			if environment.Exists(gonetboxdConstant.PowerIntentEnvironment) {
				o.Netbox = func() face.Client { return client.NewEnvironment() }
			}

			goproxmoxd.Run(x, o, s)
		},
	)
}
