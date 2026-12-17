package goclaude

import (
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/spf13/cobra"
)

func sessionDelete(c *command_context.Context) *cobra.Command {
	var confirm string
	result := &cobra.Command{
		Use:   "delete <identifier>",
		Short: "Delete a session and its data",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			parameters := &client.DeleteSessionParams{}

			if confirm != "" {
				parameters.Confirm = &confirm
			}

			c.Terminal().EmitValue(
				c.Client().DeleteSession(o.Context(), arguments[0], parameters),
			)
		},
	}
	result.Flags().StringVar(
		&confirm,
		"confirm",
		"",
		"Confirmation hash from the session detail page",
	)

	return result
}
