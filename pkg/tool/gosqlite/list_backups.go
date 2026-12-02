package gosqlite

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/spf13/cobra"
)

func listBackups(
	c face.Client,
	t *terminal.Terminal,
	instance *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-backups",
		Short: "List a store's backups, newest first",
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			r, e := c.ListBackups(
				context.Background(),
				&client.ListBackupsParams{Instance: instancePointer(instance)},
			)
			t.EmitValue(r, e)
		},
	}
}
