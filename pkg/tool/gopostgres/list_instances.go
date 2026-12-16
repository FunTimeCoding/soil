package gopostgres

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/spf13/cobra"
)

func listInstances(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-instances",
		Short: "List configured PostgreSQL instances",
		Run: func(
			command *cobra.Command,
			_ []string,
		) {
			r, e := x.Client().ListInstances(command.Context())
			x.Terminal().EmitValue(r, e)
		},
	}
}
