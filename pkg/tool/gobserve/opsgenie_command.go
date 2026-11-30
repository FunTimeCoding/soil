package gobserve

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func opsgenieCommand(c *Clients) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.OpsgenieUsage,
		Short: "Opsgenie checks",
	}
	result.AddCommand(opsgenieAlertCommand(c))

	return result
}
