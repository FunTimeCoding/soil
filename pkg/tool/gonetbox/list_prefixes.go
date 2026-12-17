package gonetbox

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/spf13/cobra"
)

func listPrefixes(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-prefixes",
		Short: "List all NetBox IP prefixes",
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			t.EmitValue(c.ListPrefixes(o.Context()))
		},
	}
}
