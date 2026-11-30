package god8y

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/god8y/constant"
	"github.com/spf13/cobra"
)

func New(
	directory string,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(check(directory, t))
	result.AddCommand(merge(directory, t))

	return result
}
