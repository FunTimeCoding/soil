package goproxmox

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmox/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/client"
	"github.com/spf13/cobra"
)

func listMachines(c *command_context.Context) *cobra.Command {
	var node string
	result := &cobra.Command{
		Use:   "list-machines",
		Short: "List virtual machines",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			var n *string

			if node != "" {
				n = &node
			}

			c.Terminal().EmitValue(
				c.Client().ListMachines(
					o.Context(),
					&client.ListMachinesParams{Instance: c.Instance(), Node: n},
				),
			)
		},
	}
	result.Flags().StringVar(&node, "node", "", "filter by node name")

	return result
}
