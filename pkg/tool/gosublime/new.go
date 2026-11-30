package gosublime

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosublime/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/face"
	"github.com/spf13/cobra"
)

func New(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	x := &Context{Client: c, Terminal: t}
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(views(x))
	result.AddCommand(read(x))
	result.AddCommand(create(x))
	result.AddCommand(edit(x))
	result.AddCommand(open(x))
	result.AddCommand(save(x))
	result.AddCommand(closeView(x))

	return result
}
