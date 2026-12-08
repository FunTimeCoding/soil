package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func listIndexes(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-indexes [table]",
		Short: "List indexes on a table",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := x.Client().ListIndexes(
				context.Background(),
				&client.ListIndexesParams{
					Instance: x.Instance(),
					Table:    arguments[0],
				},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
