package gocertificate

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"github.com/spf13/cobra"
)

func discardCommand(
	t *terminal.Terminal,
	c face.Client,
) *cobra.Command {
	return &cobra.Command{
		Use:   constant.DiscardUsage,
		Short: "Discard an open request and the key made for it",
		Args:  cobra.ExactArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			t.EmitDone(c.DiscardAuthorityRequest(o.Context(), arguments[0]))
		},
	}
}
