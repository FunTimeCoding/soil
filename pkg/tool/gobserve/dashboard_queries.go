package gobserve

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func dashboardQueries(
	c *Clients,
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
			o := c.Observe()
			defer o.Close()
			t.EmitValue(
				o.GetDashboardQueries(
					context.Background(),
					*instance,
					arguments[0],
				),
			)
		},
	}
}
