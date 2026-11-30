package goalertlog

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goalertlog/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/face"
	"github.com/spf13/cobra"
)

func New(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(alerts(c, t))
	result.AddCommand(alertsAfter(c, t))
	result.AddCommand(alertsByIdentifier(c, t))
	result.AddCommand(recent(c, t))
	result.AddCommand(topAlerts(c, t))
	result.AddCommand(status(c, t))

	return result
}
