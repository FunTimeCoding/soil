package gosecret

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosecret/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/face"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/spf13/cobra"
)

func removeCommand(
	t *terminal.Terminal,
	c face.Client,
) *cobra.Command {
	return &cobra.Command{
		Use:   constant.RemoveUsage,
		Short: "Remove one key from the secret; the other keys stay",
		Args:  cobra.ExactArgs(2),
		Run: func(
			command *cobra.Command,
			arguments []string,
		) {
			t.EmitValue(
				c.DeleteSecretValue(
					command.Context(),
					&client.DeleteSecretValueParams{
						Path: arguments[0],
						Key:  arguments[1],
					},
				),
			)
		},
	}
}
