package goaptly

import (
	"github.com/funtimecoding/soil/pkg/system/linux/debian/aptly/face"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goaptly/constant"
	"github.com/spf13/cobra"
)

func New(
	c face.AptlyClient,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(publish(c, t))
	result.AddCommand(upload(c, t))

	return result
}
