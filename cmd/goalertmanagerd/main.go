package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goalertmanagerd"
	goalertmanagerdConstant "github.com/funtimecoding/soil/pkg/tool/goalertmanagerd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertmanagerd/option"
	"github.com/funtimecoding/soil/pkg/tool/goalertmanagerd/types/instance"
)

func main() {
	s := instrument.New(goalertmanagerdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(goalertmanagerdConstant.Identity)
	a.Web()
	a.Inventory()
	a.Parse()
	o := option.New()
	o.Read(a)
	o.Alertmanager = option.BuildAlertmanager(system.User().Username)
	o.Inventory = inventory.Load[instance.Instance](
		a.GetString(argumentConstant.Inventory),
	)
	goalertmanagerd.Run(o, s)
}
