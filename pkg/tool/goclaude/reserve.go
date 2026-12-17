package goclaude

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/spf13/cobra"
)

func reserve(c *command_context.Context) *cobra.Command {
	var resumed string
	result := &cobra.Command{
		Use:   "reserve",
		Short: "Reserve the callsign of a session about to start, before Claude Code runs",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			if name := RunReserve(o.Context(), c.Client(), resumed); name != "" {
				c.Terminal().Line(name)
			}
		},
	}
	result.Flags().StringVar(
		&resumed,
		constant.ResumeFlag,
		"",
		"The session being resumed; answers its own callsign",
	)

	return result
}
