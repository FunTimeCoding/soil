package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func explain(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "explain [sql]",
		Short: "Show the query plan for a statement, read-only",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := c.Explain(
				context.Background(),
				client.ExplainJSONRequestBody{
					Instance: instancePointer(instance),
					Sql:      arguments[0],
				},
			)
			t.EmitValue(r, e)
		},
	}
}
