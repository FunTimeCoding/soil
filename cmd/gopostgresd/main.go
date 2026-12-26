package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/inventory"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd"
	gopostgresdConstant "github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/option"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gopostgresdConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gopostgresdConstant.Identity)
			gopostgresd.Arguments(a)
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.Inventory = inventory.Load[postgres_instance.Instance](
				a.GetString(argumentConstant.Inventory),
			)
			o.BackupDirectory = a.GetString(
				gopostgresdConstant.BackupDirectoryArgument,
			)
			o.BackupKeep = a.GetDuration(relationalConstant.BackupKeepArgument)
			gopostgresd.Run(x, o, s)
		},
	)
}
