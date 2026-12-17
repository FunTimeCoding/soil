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
			c *cobra.Command,
			_ []string,
		) {
			r, e := x.Client().ListInstances(c.Context())
			x.Terminal().EmitValue(r, e)
		},
	}
}
