package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func listIndexes(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-indexes [table]",
		Short: "List indexes on a table",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := c.ListIndexes(
				context.Background(),
				&client.ListIndexesParams{
					Instance: instancePointer(instance),
					Table:    arguments[0],
				},
			)
			t.EmitValue(r, e)
		},
	}
}
