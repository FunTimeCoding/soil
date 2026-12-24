package goclaude

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/spf13/cobra"
)

func sessionCalls(c *command_context.Context) *cobra.Command {
	var since string
	result := &cobra.Command{
		Use:   "calls <tool>",
		Short: "Every recorded MCP or Bash call whose tool name contains the text, across sessions, with input and outcome",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			parameters := &client.GetSessionsCallsParams{Tool: arguments[0]}

			if since != "" {
				parameters.Since = &since
			}

			c.Terminal().EmitValue(
				c.Client().GetSessionsCalls(o.Context(), parameters),
			)
		},
	}
	result.Flags().StringVar(
		&since,
		"since",
		"",
		"Only calls within this duration, such as 24h or 7d (default every recorded call)",
	)

	return result
}
