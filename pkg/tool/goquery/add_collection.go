package goquery

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"
	"github.com/spf13/cobra"
)

func addCollection(
	work string,
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	var pattern string
	result := &cobra.Command{
		Use:   "add-collection [name] [path]",
		Short: "Add or update a collection",
		Args:  cobra.ExactArgs(2),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			body := client.PostCollectionJSONRequestBody{
				Name: arguments[0],
				Path: system.ResolvePath(work, arguments[1]),
			}

			if pattern != "" {
				body.Pattern = &pattern
			}

			t.EmitDone(c.PostCollection(context.Background(), body))
		},
	}
	result.Flags().StringVar(
		&pattern,
		"pattern",
		"**/*.md",
		"Glob pattern for files to index",
	)

	return result
}
