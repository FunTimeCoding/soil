package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func tableSizes(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "table-sizes",
		Short: "Show row counts and bytes per table, largest first",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			r, e := c.TableSizes(
				context.Background(),
				&client.TableSizesParams{Instance: instancePointer(instance)},
			)
			t.EmitValue(r, e)
		},
	}
}
