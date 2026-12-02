package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func describeTable(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "describe-table [table]",
		Short: "Show columns, types, defaults and primary key for a table",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := c.DescribeTable(
				context.Background(),
				arguments[0],
				&client.DescribeTableParams{Instance: instancePointer(instance)},
			)
			t.EmitValue(r, e)
		},
	}
}
