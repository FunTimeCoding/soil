package gopostgres

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/face"
	"github.com/spf13/cobra"
)

func New(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(listInstances(c, t))
	result.AddCommand(query(c, t))
	result.AddCommand(explain(c, t))
	result.AddCommand(listSchemas(c, t))
	result.AddCommand(listTables(c, t))
	result.AddCommand(describeTable(c, t))
	result.AddCommand(listIndexes(c, t))
	result.AddCommand(tableSizes(c, t))
	result.AddCommand(createBackup(c, t))
	result.AddCommand(listBackups(c, t))
	result.AddCommand(restoreBackup(c, t))
	result.AddCommand(deleteBackup(c, t))

	return result
}
