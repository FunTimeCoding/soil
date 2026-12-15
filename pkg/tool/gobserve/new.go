package gobserve

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	"github.com/spf13/cobra"
)

func New(
	c *Clients,
	l *option.Log,
	amtoolDirectory string,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(alertCommand(c, t))
	result.AddCommand(silenceCommand(c, t))
	result.AddCommand(dashboardCommand(c, t))
	result.AddCommand(logCommand(c, l, t))
	result.AddCommand(historyCommand(c, t))
	result.AddCommand(sentryCommand(c, t))
	result.AddCommand(kubernetesCommand(c))
	result.AddCommand(opsgenieCommand(c))
	result.AddCommand(alertmanagerCommand(amtoolDirectory))

	return result
}
