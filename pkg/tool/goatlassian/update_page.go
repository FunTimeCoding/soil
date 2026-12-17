package goatlassian

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/face"
	"github.com/spf13/cobra"
)

func updatePage(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var message string
	result := &cobra.Command{
		Use:   "update-page [identifier] [title] [body]",
		Short: "Update a Confluence page with markdown content",
		Args:  cobra.ExactArgs(3),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			var m *string

			if message != "" {
				m = &message
			}

			t.EmitValue(
				c.UpdatePage(
					o.Context(),
					arguments[0],
					arguments[1],
					arguments[2],
					m,
				),
			)
		},
	}
	result.Flags().StringVar(&message, "message", "", "version comment")

	return result
}
