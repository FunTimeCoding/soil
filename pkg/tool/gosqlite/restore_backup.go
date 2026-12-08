package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func restoreBackup(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "restore-backup [backup]",
		Short: "Restore a backup over its store; refused while anything holds the store open",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := x.Client().RestoreBackup(
				context.Background(),
				arguments[0],
				client.RestoreBackupJSONRequestBody{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
