package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlite/command_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func tableSizes(x *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "table-sizes",
		Short: "Show row counts and bytes per table, largest first",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			r, e := x.Client().TableSizes(
				context.Background(),
				&client.TableSizesParams{Instance: x.Instance()},
			)
			x.Terminal().EmitValue(r, e)
		},
	}
}
