package gografana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/spf13/cobra"
)

func list(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List every dashboard in git or in Grafana, and who last edited it",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.GetDashboards(context.Background(), *instance))
		},
	}
}
