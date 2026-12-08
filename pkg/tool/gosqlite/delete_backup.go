package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func deleteBackup(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "delete-backup [backup]",
		Short: "Delete a backup of a store",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			e := x.Client().DeleteBackup(
				context.Background(),
				arguments[0],
				&client.DeleteBackupParams{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(arguments[0], e)
		},
	}
}
