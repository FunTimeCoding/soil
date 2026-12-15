package gosecret

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosecret/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/face"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/spf13/cobra"
)

func deleteCommand(
	t *terminal.Terminal,
	c face.Client,
) *cobra.Command {
	return &cobra.Command{
		Use:   constant.DeleteUsage,
		Short: "Delete an emptied secret with its whole history; one still holding keys is refused",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			t.EmitValue(
				c.DeleteSecret(
					context.Background(),
					&client.DeleteSecretParams{Path: arguments[0]},
				),
			)
		},
	}
}
