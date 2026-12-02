package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func deleteBackup(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "delete-backup [backup]",
		Short: "Delete a backup of a store",
		Args:  cobra.ExactArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			e := c.DeleteBackup(
				context.Background(),
				arguments[0],
				&client.DeleteBackupParams{Instance: instancePointer(instance)},
			)
			t.EmitValue(arguments[0], e)
		},
	}
}
