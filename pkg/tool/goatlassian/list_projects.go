package goatlassian

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/face"
	"github.com/spf13/cobra"
)

func listProjects(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-projects",
		Short: "List all visible Jira projects",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.ListProjects(o.Context()))
		},
	}
}
