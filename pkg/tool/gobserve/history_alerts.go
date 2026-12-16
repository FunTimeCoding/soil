package gobserve

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/spf13/cobra"
)

func historyAlerts(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "alerts [name]",
		Short: "List every recorded alert with the name across the 30-day retention",
		Args:  cobra.ExactArgs(1),
		Run: func(
			command *cobra.Command,
			arguments []string,
		) {
			o := c.Observe()
			defer o.Close()
			t.EmitValue(
				o.GetHistory(
					command.Context(),
					&client.GetHistoryParams{Name: &arguments[0]},
				),
			)
		},
	}
}
