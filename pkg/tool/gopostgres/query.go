package gopostgres

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgres/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/spf13/cobra"
)

func query(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "query [sql]",
		Short: "Execute SQL against a PostgreSQL instance",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := x.Client().Query(
				context.Background(),
				client.QueryJSONRequestBody{
					Instance: x.Instance(),
					Sql:      arguments[0],
				},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
