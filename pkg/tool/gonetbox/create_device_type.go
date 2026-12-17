package gonetbox

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func createDeviceType(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var manufacturer string
	result := &cobra.Command{
		Use:   "create-device-type [model]",
		Short: "Create a NetBox device type",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			t.EmitValue(
				c.CreateDeviceType(o.Context(), arguments[0], manufacturer),
			)
		},
	}
	result.Flags().StringVar(
		&manufacturer,
		"manufacturer",
		"",
		"manufacturer name (required)",
	)
	errors.PanicOnError(result.MarkFlagRequired("manufacturer"))

	return result
}
