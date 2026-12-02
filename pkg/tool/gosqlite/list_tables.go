package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func listTables(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-tables",
		Short: "List tables and views in a store",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			r, e := c.ListTables(
				context.Background(),
				&client.ListTablesParams{Instance: instancePointer(instance)},
			)
			t.EmitValue(r, e)
		},
	}
}
