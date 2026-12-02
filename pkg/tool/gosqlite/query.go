package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func query(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "query [sql]",
		Short: "Run SQL against a store, writes included; the last statement's rows answer",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := c.Query(
				context.Background(),
				client.QueryJSONRequestBody{
					Instance: instancePointer(instance),
					Sql:      arguments[0],
				},
			)
			t.EmitValue(r, e)
		},
	}
}
