package gobserve

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func alertmanagerCommand(amtoolDirectory string) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.AlertmanagerUsage,
		Short: "Alertmanager tooling",
	}
	result.AddCommand(alertmanagerContextCommand(amtoolDirectory))

	return result
}
