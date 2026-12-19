package gohook

import (
	"github.com/funtimecoding/soil/pkg/tool/gohook/configuration"
	"github.com/funtimecoding/soil/pkg/tool/gohook/constant"
	"github.com/spf13/cobra"
)

func listCommand(root string) *cobra.Command {
	return &cobra.Command{
		Use:   constant.List,
		Short: "Show hooks, jobs and the change range each hook would use",
		Args:  cobra.NoArgs,
		Run: func(
			c *cobra.Command,
			_ []string,
		) {
			List(c.Context(), configuration.Load(root))
		},
	}
}
