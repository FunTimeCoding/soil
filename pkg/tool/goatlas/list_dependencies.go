package goatlas

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/spf13/cobra"
)

func listDependencies(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-dependencies [place]",
		Short: "List each daemon's peers, the place each is dialed at and whether it rests",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			var place string

			if len(arguments) > 0 {
				place = arguments[0]
			}

			t.EmitValue(c.ListDependencies(context.Background(), place))
		},
	}
}
