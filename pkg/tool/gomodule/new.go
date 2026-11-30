package gomodule

import (
	"github.com/funtimecoding/soil/pkg/go_mod/check/version/option"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomodule/constant"
	"github.com/spf13/cobra"
)

func New(
	directory string,
	v *option.Version,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(updateCommand(directory, t))
	result.AddCommand(versionCommand(directory, v, t))
	result.AddCommand(licenseCommand(directory))
	result.AddCommand(staleCommand(directory))
	result.AddCommand(vulnerabilityCommand(directory, t))

	return result
}
