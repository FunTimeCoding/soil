package gonetbox

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func removeDeviceLabel(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "remove-device-label [device] [key]",
		Short: "Remove a label from a device",
		Args:  cobra.ExactArgs(2),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			t.EmitDone(
				c.RemoveDeviceLabel(o.Context(), arguments[0], arguments[1]),
			)
		},
	}
}
