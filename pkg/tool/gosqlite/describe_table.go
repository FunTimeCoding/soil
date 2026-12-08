package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func describeTable(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "describe-table [table]",
		Short: "Show columns, types, defaults and primary key for a table",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := x.Client().DescribeTable(
				context.Background(),
				arguments[0],
				&client.DescribeTableParams{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
