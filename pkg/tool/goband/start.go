package goband

import (
	"github.com/funtimecoding/soil/pkg/tool/goband/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/client"
	"github.com/spf13/cobra"
)

func start(x *Context) *cobra.Command {
	var confirmed bool
	result := &cobra.Command{
		Use:   "start",
		Short: "Power on a machine that is off",
		Args:  cobra.NoArgs,
		Run: func(
			command *cobra.Command,
			_ []string,
		) {
			requestPower(
				command.Context(),
				x,
				client.PowerRequestOperationStart,
				false,
				confirmed,
				constant.StartDescription,
			)
		},
	}
	f := result.Flags()
	f.BoolVar(
		&confirmed,
		constant.YesArgument,
		false,
		"execute the power on instead of describing it",
	)

	return result
}
