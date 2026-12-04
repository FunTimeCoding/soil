package gosalt

import (
	"github.com/funtimecoding/soil/pkg/tool/gosalt/constant"
	"github.com/spf13/cobra"
)

func factsFlag(
	c *cobra.Command,
	snapshots *[]string,
) {
	c.Flags().StringSliceVar(
		snapshots,
		constant.FactsArgument,
		nil,
		constant.FactsUsage,
	)
}
