package gobserve

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func kubernetesCommand(c *Clients) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.KubernetesUsage,
		Short: "Kubernetes checks",
	}
	result.AddCommand(kubernetesEventCommand(c))

	return result
}
