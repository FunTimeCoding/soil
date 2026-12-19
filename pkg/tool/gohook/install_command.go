package gohook

import (
	"github.com/funtimecoding/soil/pkg/tool/gohook/configuration"
	"github.com/funtimecoding/soil/pkg/tool/gohook/constant"
	"github.com/spf13/cobra"
)

func installCommand(root string) *cobra.Command {
	return &cobra.Command{
		Use:   constant.Install,
		Short: "Write hook stubs for every hook the configuration names",
		Args:  cobra.NoArgs,
		Run: func(
			c *cobra.Command,
			_ []string,
		) {
			Install(c.Context(), configuration.Load(root))
		},
	}
}
