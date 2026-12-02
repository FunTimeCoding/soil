package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func createBackup(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "create-backup",
		Short: "Back up a store while its owner keeps running",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			r, e := c.CreateBackup(
				context.Background(),
				client.CreateBackupJSONRequestBody{
					Instance: instancePointer(instance),
				},
			)
			t.EmitValue(r, e)
		},
	}
}
