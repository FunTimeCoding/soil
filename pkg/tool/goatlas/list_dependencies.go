package goatlas

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
	"github.com/spf13/cobra"
)

func listDependencies(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list-dependencies [host]",
		Short: "List each daemon's peers, the host each is dialed at and whether it rests",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			f := dependency_filter.New()

			if len(arguments) > 0 {
				f.Host(arguments[0])
			}

			t.EmitValue(c.ListDependencies(o.Context(), f))
		},
	}
}
