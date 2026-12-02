package gosqlite

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/spf13/cobra"
)

func New(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var instance string
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.PersistentFlags().StringVar(
		&instance,
		constant.InstanceFlag,
		"",
		constant.InstanceUsage,
	)
	result.AddCommand(listInstances(c, t))
	result.AddCommand(listTables(c, t, &instance))
	result.AddCommand(describeTable(c, t, &instance))
	result.AddCommand(listIndexes(c, t, &instance))
	result.AddCommand(tableSizes(c, t, &instance))
	result.AddCommand(query(c, t, &instance))
	result.AddCommand(explain(c, t, &instance))
	result.AddCommand(createBackup(c, t, &instance))
	result.AddCommand(listBackups(c, t, &instance))
	result.AddCommand(restoreBackup(c, t, &instance))
	result.AddCommand(deleteBackup(c, t, &instance))

	return result
}
