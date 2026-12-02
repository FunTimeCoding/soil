package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func restoreBackup(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "restore-backup [backup]",
		Short: "Restore a backup over its store; refused while anything holds the store open",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			r, e := c.RestoreBackup(
				context.Background(),
				arguments[0],
				client.RestoreBackupJSONRequestBody{
					Instance: instancePointer(instance),
				},
			)
			t.EmitValue(r, e)
		},
	}
}
