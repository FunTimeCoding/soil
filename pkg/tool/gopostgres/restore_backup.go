package gopostgres

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func restoreBackup(x *command_context.Context) *cobra.Command {
	var target string
	result := &cobra.Command{
		Use:   "restore-backup [backup]",
		Short: "Restore a backup into a new database, or in place when the target is the instance's own",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			b := client.RestoreBackupJSONRequestBody{Instance: x.Instance()}

			if target != "" {
				b.Target = &target
			}

			r, e := x.Client().RestoreBackup(
				context.Background(),
				arguments[0],
				b,
			)
			x.Terminal().EmitValue(r, e)
		},
	}
	result.Flags().StringVar(
		&target,
		"target",
		"",
		"Database to restore into (default: a new <database>_restore_<backup>)",
	)

	return result
}
