package gobserve

import (
	"github.com/funtimecoding/soil/pkg/prometheus/amtool"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func alertmanagerContextCommand(amtoolDirectory string) *cobra.Command {
	return &cobra.Command{
		Use:   constant.ContextUsage,
		Short: "List amtool's Alertmanager contexts, or switch to one",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			selected := ""

			if len(arguments) > 0 {
				selected = arguments[0]
			}

			amtool.Run(amtoolDirectory, selected)
		},
	}
}
