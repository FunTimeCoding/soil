package gonetbox

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func listTunnelTerminations(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-tunnel-terminations",
		Short: "List all NetBox tunnel terminations",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.ListTunnelTerminations(o.Context()))
		},
	}
}
