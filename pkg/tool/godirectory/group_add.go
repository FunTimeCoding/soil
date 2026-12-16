package godirectory

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/face"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/client"
	"github.com/spf13/cobra"
)

func groupAdd(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "add <name> <account>",
		Short: "Add a user to a group",
		Args:  cobra.ExactArgs(2),
		Run: func(
			command *cobra.Command,
			a []string,
		) {
			t.EmitValue(
				c.PostGroupNameMember(
					command.Context(),
					a[0],
					client.PostGroupNameMemberJSONRequestBody{Account: a[1]},
				),
			)
		},
	}
}
