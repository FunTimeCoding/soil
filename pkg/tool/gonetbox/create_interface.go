package gonetbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func createInterface(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var interfaceType string
	var physicalAddress string
	var managementOnly bool
	result := &cobra.Command{
		Use:   "create-interface [device] [name]",
		Short: "Create a network interface on a device",
		Args:  cobra.ExactArgs(2),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			t.EmitValue(
				c.CreateInterface(
					context.Background(),
					arguments[0],
					arguments[1],
					interfaceType,
					physicalAddress,
					managementOnly,
				),
			)
		},
	}
	result.Flags().StringVar(
		&interfaceType,
		"type",
		"",
		"interface type (e.g. 1000base-t)",
	)
	result.Flags().BoolVar(
		&managementOnly,
		"management-only",
		false,
		"mark the interface as serving only management, such as an out-of-band controller",
	)
	result.Flags().StringVar(
		&physicalAddress,
		"physical-address",
		"",
		"MAC address to create and assign to the interface",
	)
	errors.PanicOnError(result.MarkFlagRequired("type"))

	return result
}
