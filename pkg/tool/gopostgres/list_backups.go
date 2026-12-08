package gopostgres

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func listBackups(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-backups",
		Short: "List an instance's backups, newest first",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			r, e := x.Client().ListBackups(
				context.Background(),
				&client.ListBackupsParams{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
