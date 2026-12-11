package gobserve

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func dashboardList(
	c *Clients,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List every dashboard in git or in Grafana, and who last edited it",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			o := c.Observe()
			defer o.Close()
			t.EmitValue(o.GetDashboards(context.Background(), *instance))
		},
	}
}
