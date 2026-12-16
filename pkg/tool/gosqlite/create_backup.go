package gosqlite

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func createBackup(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "create-backup",
		Short: "Back up a store while its owner keeps running",
		Run: func(
			command *cobra.Command,
			_ []string,
		) {
			r, e := x.Client().CreateBackup(
				command.Context(),
				client.CreateBackupJSONRequestBody{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
