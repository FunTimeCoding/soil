package gosalt

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/constant"
	"github.com/spf13/cobra"
)

func New(
	work string,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(orphans(work, t))
	result.AddCommand(why(work, t))
	result.AddCommand(trace(work, t))
	result.AddCommand(compare(work, t))
	result.AddCommand(owned(work, t))

	return result
}
