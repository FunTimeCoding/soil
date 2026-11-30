package gomaintlog

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlog/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/face"
	"github.com/spf13/cobra"
)

func New(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(entries(c, t))
	result.AddCommand(add(c, t))
	result.AddCommand(update(c, t))
	result.AddCommand(remove(c, t))
	result.AddCommand(status(c, t))

	return result
}
