package goalertlog

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/face"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/client"
	"github.com/spf13/cobra"
)

func alerts(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var after int
	var limit int
	var identifiers []int
	result := &cobra.Command{
		Use:   "alerts [name]",
		Short: "List recorded alerts by name, page past --after, or read --identifier",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			command *cobra.Command,
			a []string,
		) {
			p := &client.GetAlertsParams{}

			if len(a) == 1 {
				p.Name = &a[0]
			}

			if command.Flags().Changed("after") {
				p.After = &after
			}

			if limit > 0 {
				p.Limit = &limit
			}

			if len(identifiers) > 0 {
				p.Identifier = &identifiers
			}

			t.EmitValue(c.GetAlerts(context.Background(), p))
		},
	}
	result.Flags().IntVar(
		&after,
		"after",
		0,
		"return alerts after this identifier",
	)
	result.Flags().IntVar(
		&limit,
		"limit",
		0,
		"records per page with --after, at most 25",
	)
	result.Flags().IntSliceVar(
		&identifiers,
		"identifier",
		nil,
		"identifier to read, repeatable",
	)

	return result
}
