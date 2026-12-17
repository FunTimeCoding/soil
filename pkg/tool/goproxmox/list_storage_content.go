package goproxmox

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmox/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/client"
	"github.com/spf13/cobra"
)

func listStorageContent(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-storage-content [node] [storage]",
		Short: "List content on a storage backend",
		Args:  cobra.ExactArgs(2),
		Run: func(
			o *cobra.Command,
			a []string,
		) {
			c.Terminal().EmitValue(
				c.Client().ListStorageContent(
					o.Context(),
					a[0],
					a[1],
					&client.ListStorageContentParams{Instance: c.Instance()},
				),
			)
		},
	}
}
