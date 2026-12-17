package goatlassian

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/face"
	"github.com/spf13/cobra"
)

func listSpaces(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-spaces",
		Short: "List all visible Confluence spaces",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.ListSpaces(o.Context()))
		},
	}
}
