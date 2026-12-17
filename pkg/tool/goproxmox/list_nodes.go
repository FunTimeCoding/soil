package goproxmox

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmox/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/client"
	"github.com/spf13/cobra"
)

func listNodes(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-nodes",
		Short: "List Proxmox nodes",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			c.Terminal().EmitValue(
				c.Client().ListNodes(
					o.Context(),
					&client.ListNodesParams{Instance: c.Instance()},
				),
			)
		},
	}
}
