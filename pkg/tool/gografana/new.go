package gografana

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gografana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/face"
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
	result.AddCommand(list(c, t))
	result.AddCommand(get(c, t))
	result.AddCommand(queries(c, t))
	result.AddCommand(export(c, t))

	return result
}
