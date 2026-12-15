package gobserve

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/spf13/cobra"
	"time"
)

func historyTop(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	var count int
	var start string
	var end string
	result := &cobra.Command{
		Use:   "top",
		Short: "List the most frequent alerts in a window, the last day by default",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			to := time.Now()

			if end != "" {
				to = soilTime.Parse(time.RFC3339, end)
			}

			from := to.AddDate(0, 0, -1)

			if start != "" {
				from = soilTime.Parse(time.RFC3339, start)
			}

			o := c.Observe()
			defer o.Close()
			t.EmitValue(
				o.GetHistoryTop(
					context.Background(),
					&client.GetHistoryTopParams{
						N:     &count,
						Start: &from,
						End:   &to,
					},
				),
			)
		},
	}
	result.Flags().IntVar(&count, "count", 10, "how many alerts")
	result.Flags().StringVar(&start, "start", "", "window start, RFC3339")
	result.Flags().StringVar(&end, "end", "", "window end, RFC3339")

	return result
}
