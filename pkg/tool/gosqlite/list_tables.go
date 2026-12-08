package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func listTables(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-tables",
		Short: "List tables and views in a store",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			r, e := x.Client().ListTables(
				context.Background(),
				&client.ListTablesParams{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
