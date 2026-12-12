package gobserve

import (
	"github.com/funtimecoding/soil/pkg/prometheus/check/loki/option"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func New(
	c *Clients,
	l *option.Loki,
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
	result.AddCommand(logCommand(c, l))
	result.AddCommand(sentryCommand(c, t))
	result.AddCommand(kubernetesCommand(c))
	result.AddCommand(opsgenieCommand(c))
	result.AddCommand(alertmanagerCommand(amtoolDirectory))

	return result
}
