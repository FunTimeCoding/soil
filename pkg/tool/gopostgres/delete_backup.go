package gopostgres

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func deleteBackup(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "delete-backup [backup]",
		Short: "Delete a backup and its checksum",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			x.Terminal().EmitDone(
				x.Client().DeleteBackup(
					context.Background(),
					arguments[0],
					&client.DeleteBackupParams{Instance: x.Instance()},
				),
			)
		},
	}
}
