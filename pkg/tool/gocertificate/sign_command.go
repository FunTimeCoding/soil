package gocertificate

import (
	"github.com/funtimecoding/soil/pkg/console/prompt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"github.com/spf13/cobra"
	"io"
	"time"
)

func signCommand(
	t *terminal.Terminal,
	c face.Client,
	input io.Reader,
	open func() (*prompt.Prompt, error),
	clock func() time.Time,
) *cobra.Command {
	return &cobra.Command{
		Use:   constant.SignUsage,
		Short: "Sign an open request with the root's key from standard input",
		Long:  "The key is read from standard input and used here. Only the signed certificate is sent.",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			o *cobra.Command,
			arguments []string,
		) {
			name := ""

			if len(arguments) > 0 {
				name = arguments[0]
			}

			if e := signRequest(
				o.Context(),
				c,
				input,
				open,
				name,
				clock(),
			); e != nil {
				t.Exitln(e)
			}
		},
	}
}
