package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func explain(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "explain [sql]",
		Short: "Show the query plan for a statement, read-only",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := x.Client().Explain(
				context.Background(),
				client.ExplainJSONRequestBody{
					Instance: x.Instance(),
					Sql:      arguments[0],
				},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
