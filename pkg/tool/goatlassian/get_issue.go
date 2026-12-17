package goatlassian

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/face"
	"github.com/spf13/cobra"
)

func getIssue(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var comments bool
	result := &cobra.Command{
		Use:   "get-issue [key]",
		Short: "Get a Jira issue by key",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			t.EmitValue(c.GetIssue(o.Context(), arguments[0], comments))
		},
	}
	result.Flags().BoolVar(
		&comments,
		"comments",
		false,
		"Include the issue's comments",
	)

	return result
}
