package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd"
	gopostgresdConstant "github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/option"
)

func main() {
	s := instrument.New(gopostgresdConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gopostgresdConstant.Identity)
	gopostgresd.Arguments(a)
	a.Metric()
	a.Parse()
	o := option.New()
	o.Metric.Address = a.MetricAddress()
	o.Read(a)
	o.Inventory = inventory.Load[instance.Instance](
		a.GetString(argumentConstant.Inventory),
	)
	o.BackupDirectory = a.GetString(gopostgresdConstant.BackupDirectoryArgument)
	gopostgresd.Run(o, s)
}
