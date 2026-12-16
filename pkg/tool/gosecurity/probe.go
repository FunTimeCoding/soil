package gosecurity

import (
	"context"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/face"
	"github.com/spf13/cobra"
)

func probe(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   "probe [host]",
		Short: "Probe one host now, or every host without one, and show each stored host's fresh row",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			_ *cobra.Command,
			a []string,
		) {
			var host string

			if len(a) > 0 {
				host = a[0]
			}

			t.EmitValue(c.ProbeSystems(context.Background(), host))
		},
	}
}
