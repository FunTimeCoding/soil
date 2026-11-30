package gohook

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gohook/constant"
	"github.com/spf13/cobra"
)

func New(
	root string,
	input func() string,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(installCommand(root))
	result.AddCommand(uninstallCommand(root))
	result.AddCommand(runCommand(root, input, t))
	result.AddCommand(listCommand(root))

	return result
}
