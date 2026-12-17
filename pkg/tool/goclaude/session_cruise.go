package goclaude

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/spf13/cobra"
)

func sessionCruise(c *command_context.Context) *cobra.Command {
	return &cobra.Command{
		Use:   "cruise <id-or-name> [on|off]",
		Short: "Show a session's cruise grace, or set it",
		Args:  cobra.RangeArgs(1, 2),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			identifier := resolveSession(o.Context(), c, arguments[0])

			if identifier == "" {
				return
			}

			if len(arguments) == 1 {
				c.Terminal().EmitValue(
					c.Client().GetSessionCruise(o.Context(), identifier),
				)

				return
			}

			c.Terminal().EmitValue(
				c.Client().PostSessionCruise(
					o.Context(),
					identifier,
					client.CruiseRequest{Grace: arguments[1]},
				),
			)
		},
	}
}
