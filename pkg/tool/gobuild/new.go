package gobuild

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobuild/constant"
	"github.com/spf13/cobra"
)

func New(
	directory string,
	home string,
) *cobra.Command {
	result := &cobra.Command{
		Use:           constant.Identity.Usage(),
		Short:         constant.Identity.Description(),
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		RunE: func(
			c *cobra.Command,
			_ []string,
		) error {
			return fmt.Errorf("a command is required\n\n%s", c.UsageString())
		},
	}
	result.AddCommand(buildCommand(directory))
	result.AddCommand(installCommand(directory, home))
	result.AddCommand(staleCommand(directory, home))

	return result
}
