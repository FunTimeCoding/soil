package godirectory

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/face"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/client"
	"github.com/spf13/cobra"
)

func groupCreate(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "create <name>",
		Short: "Create a directory group",
		Args:  cobra.ExactArgs(1),
		Run: func(
			command *cobra.Command,
			a []string,
		) {
			t.EmitValue(
				c.PostGroup(
					command.Context(),
					client.PostGroupJSONRequestBody{Name: a[0]},
				),
			)
		},
	}
}
