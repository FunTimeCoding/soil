package gografana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/spf13/cobra"
	"strings"
)

func export(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "export <identifier>",
		Short: "Print a dashboard as Grafana holds it in the compact format; what the format cannot keep goes to stderr",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			v, e := c.GetDashboardExport(
				context.Background(),
				*instance,
				arguments[0],
			)

			if e != nil {
				t.EmitDone(e)

				return
			}

			t.Line(strings.TrimSuffix(v.File, "\n"))

			for _, d := range v.Dropped {
				t.Noticeln(d)
			}
		},
	}
}
