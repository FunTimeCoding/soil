package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func query(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "query [sql]",
		Short: "Run SQL against a store, writes included; the last statement's rows answer",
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
