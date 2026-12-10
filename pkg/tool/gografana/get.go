package gografana

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/spf13/cobra"
)

func get(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "get <identifier>",
		Short: "Show a dashboard's file from git beside the model Grafana holds",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			t.EmitValue(
				c.GetDashboard(context.Background(), *instance, arguments[0]),
			)
		},
	}
}
