package goproxmox

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmox/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/client"
	"github.com/spf13/cobra"
)

func listSnippets(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "list-snippets",
		Short: "List snippet files",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			c.Terminal().EmitValue(
				c.Client().ListSnippets(
					o.Context(),
					&client.ListSnippetsParams{Instance: c.Instance()},
				),
			)
		},
	}
}
