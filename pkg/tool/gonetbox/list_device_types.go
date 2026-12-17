package gonetbox

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func listDeviceTypes(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-device-types",
		Short: "List all NetBox device types",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.ListDeviceTypes(o.Context()))
		},
	}
}
