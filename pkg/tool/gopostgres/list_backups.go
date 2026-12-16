package gopostgres

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func listBackups(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-backups",
		Short: "List an instance's backups, newest first",
		Run: func(
			command *cobra.Command,
			_ []string,
		) {
			r, e := x.Client().ListBackups(
				command.Context(),
				&client.ListBackupsParams{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
