package gografana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/spf13/cobra"
)

func queries(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "queries <identifier>",
		Short: "List each panel's title, kind and query as Grafana holds them",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			t.EmitValue(
				c.GetDashboardQueries(
					context.Background(),
					*instance,
					arguments[0],
				),
			)
		},
	}
}
