package gopostgres

import (
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/face"
	"github.com/spf13/cobra"
)

func New(
	v face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	x := command_context.New(v, t)
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.PersistentFlags().StringVar(
		x.Instance(),
		inventoryConstant.InstanceFlag,
		"",
		inventoryConstant.InstanceUsage,
	)
	result.AddCommand(listInstances(x))
	result.AddCommand(query(x))
	result.AddCommand(explain(x))
	result.AddCommand(listSchemas(x))
	result.AddCommand(listTables(x))
	result.AddCommand(describeTable(x))
	result.AddCommand(listIndexes(x))
	result.AddCommand(tableSizes(x))
	result.AddCommand(createBackup(x))
	result.AddCommand(listBackups(x))
	result.AddCommand(restoreBackup(x))
	result.AddCommand(deleteBackup(x))

	return result
}
