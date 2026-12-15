package gobserve

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func historyCommand(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.HistoryUsage,
		Short: "Alert history through gobserved - what fired on every instance and when, kept 30 days",
	}
	result.AddCommand(historyRecent(c, t))
	result.AddCommand(historyAlerts(c, t))
	result.AddCommand(historyTop(c, t))
	result.AddCommand(historyStatus(c, t))

	return result
}
