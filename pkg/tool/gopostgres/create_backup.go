package gopostgres

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func createBackup(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "create-backup",
		Short: "Dump an instance's database to a new backup",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			r, e := x.Client().CreateBackup(
				context.Background(),
				client.CreateBackupJSONRequestBody{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
