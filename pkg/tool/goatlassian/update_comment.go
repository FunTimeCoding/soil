package goatlassian

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/face"
	"github.com/spf13/cobra"
)

func updateComment(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "update-comment [key] [comment-id] [body]",
		Short: "Update a Jira issue comment",
		Args:  cobra.ExactArgs(3),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			t.EmitDone(
				c.UpdateComment(
					o.Context(),
					arguments[0],
					arguments[1],
					arguments[2],
				),
			)
		},
	}
}
