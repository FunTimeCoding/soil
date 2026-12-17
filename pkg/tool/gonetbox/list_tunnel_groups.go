package gonetbox

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func listTunnelGroups(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-tunnel-groups",
		Short: "List all NetBox tunnel groups",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.ListTunnelGroups(o.Context()))
		},
	}
}
