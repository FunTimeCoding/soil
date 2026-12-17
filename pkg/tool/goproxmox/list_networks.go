package goproxmox

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmox/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/client"
	"github.com/spf13/cobra"
)

func listNetworks(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-networks [node]",
		Short: "List network interfaces on a node",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			a []string,
		) {
			c.Terminal().EmitValue(
				c.Client().ListNetworks(
					o.Context(),
					a[0],
					&client.ListNetworksParams{Instance: c.Instance()},
				),
			)
		},
	}
}
