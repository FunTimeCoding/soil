package gobserve

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func dashboardGet(
	c *Clients,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "get <identifier>",
		Short: "Show a dashboard's file from git beside the model Grafana holds",
		Args:  cobra.ExactArgs(1),
		Run: func(
			command *cobra.Command,
			arguments []string,
		) {
			o := c.Observe()
			defer o.Close()
			t.EmitValue(
				o.GetDashboard(command.Context(), *instance, arguments[0]),
			)
		},
	}
}
