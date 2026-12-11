package gobserve

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func dashboardCommand(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.DashboardUsage,
		Short: "Grafana dashboards through gobserved - what git holds beside what Grafana holds",
	}
	instance := new("")
	result.PersistentFlags().StringVar(
		instance,
		constant.InstanceFlag,
		"",
		constant.InstanceUsage,
	)
	result.AddCommand(dashboardList(c, t, instance))
	result.AddCommand(dashboardGet(c, t, instance))
	result.AddCommand(dashboardQueries(c, t, instance))
	result.AddCommand(dashboardExport(c, t, instance))

	return result
}
