package gonetbox

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func removeChoiceSetChoice(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "remove-choice-set-choice [name] [choice]",
		Short: "Remove one choice from a custom field choice set",
		Args:  cobra.ExactArgs(2),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			t.EmitValue(
				c.RemoveChoiceSetChoice(
					o.Context(),
					arguments[0],
					arguments[1],
				),
			)
		},
	}
}
