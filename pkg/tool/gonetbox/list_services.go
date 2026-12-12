package gonetbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func listServices(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var device string
	var machine string
	result := &cobra.Command{
		Use:   "list-services",
		Short: "List services, every one or one device's or virtual machine's",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.ListServices(context.Background(), device, machine))
		},
	}
	result.Flags().StringVar(&device, "device", "", "only this device's")
	result.Flags().StringVar(
		&machine,
		"virtual-machine",
		"",
		"only this virtual machine's",
	)

	return result
}
