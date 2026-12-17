package goproxmox

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmox/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/client"
	"github.com/spf13/cobra"
)

func listStorages(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-storages [node]",
		Short: "List storage backends on a node",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			a []string,
		) {
			c.Terminal().EmitValue(
				c.Client().ListStorages(
					o.Context(),
					a[0],
					&client.ListStoragesParams{Instance: c.Instance()},
				),
			)
		},
	}
}
