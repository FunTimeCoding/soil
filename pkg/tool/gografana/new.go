package gografana

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gografana/constant"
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
	instance := new("")
	result.PersistentFlags().StringVar(
		instance,
		constant.InstanceFlag,
		"",
		constant.InstanceUsage,
	)
	result.AddCommand(list(c, t, instance))
	result.AddCommand(get(c, t, instance))
	result.AddCommand(queries(c, t, instance))
	result.AddCommand(export(c, t, instance))

	return result
}
