package gosalt

import (
	"github.com/funtimecoding/soil/pkg/tool/gosalt/constant"
	"github.com/spf13/cobra"
)

func pillarFlag(
	c *cobra.Command,
	pillar *[]string,
) {
	c.Flags().StringSliceVar(
		pillar,
		constant.PillarArgument,
		nil,
		constant.PillarUsage,
	)
}
