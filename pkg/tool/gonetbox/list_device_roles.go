package gonetbox

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func listDeviceRoles(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-device-roles",
		Short: "List all NetBox device roles",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.ListDeviceRoles(o.Context()))
		},
	}
}
