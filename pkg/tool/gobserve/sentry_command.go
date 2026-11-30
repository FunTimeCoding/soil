package gobserve

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func sentryCommand(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.SentryUsage,
		Short: "Sentry checks",
	}
	result.AddCommand(sentryIssueCommand(c, t))
	result.AddCommand(sentryReleaseCommand(c, t))

	return result
}
