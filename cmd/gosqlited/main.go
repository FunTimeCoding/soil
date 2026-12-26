package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/inventory"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited"
	gosqlitedConstant "github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/option"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, gosqlitedConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gosqlitedConstant.Identity)
			gosqlited.Arguments(a)
			a.Parse()
			o := option.New()
			o.Read(a)
			o.Metric.Address = a.MetricAddress()
			o.Inventory = inventory.Load[sqlite_instance.Instance](
				a.GetString(argumentConstant.Inventory),
			)
			o.BackupDirectory = a.GetString(
				gosqlitedConstant.BackupDirectoryArgument,
			)
			o.BackupKeep = a.GetDuration(relationalConstant.BackupKeepArgument)
			gosqlited.Run(x, o, s)
		},
	)
}
