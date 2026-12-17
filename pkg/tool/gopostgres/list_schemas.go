package gopostgres

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func listSchemas(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-schemas",
		Short: "List schemas in the active database",
		Run: func(
			c *cobra.Command,
			_ []string,
		) {
			r, e := x.Client().ListSchemas(
				c.Context(),
				&client.ListSchemasParams{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
