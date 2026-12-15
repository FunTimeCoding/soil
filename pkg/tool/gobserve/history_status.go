package gobserve

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/spf13/cobra"
)

func historyStatus(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show how many records are kept, the newest identifier and the last read",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			o := c.Observe()
			defer o.Close()
			t.EmitValue(o.GetHistoryStatus(context.Background()))
		},
	}
}
