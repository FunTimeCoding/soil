package gohabitica

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gohabitica/constant"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/face"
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
	result.AddCommand(tasks(c, t))
	result.AddCommand(create(c, t))
	result.AddCommand(score(c, t))
	result.AddCommand(tags(c, t))
	result.AddCommand(statistic(c, t))
	result.AddCommand(cron(c, t))
	result.AddCommand(allocate(c, t))
	result.AddCommand(gear(c, t))
	result.AddCommand(equip(c, t))

	return result
}
