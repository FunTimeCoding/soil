package goclaude

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/spf13/cobra"
)

func sessionHeatmap(c *command_context.Context) *cobra.Command {
	var bash bool
	result := &cobra.Command{
		Use:   "heatmap",
		Short: "Aggregate tool usage across sessions",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			c.Terminal().EmitValue(
				c.Client().GetSessionsHeatmap(
					o.Context(),
					&client.GetSessionsHeatmapParams{Bash: &bash},
				),
			)
		},
	}
	result.Flags().BoolVar(
		&bash,
		constant.BashProgram,
		false,
		"Break down Bash calls by command",
	)

	return result
}
