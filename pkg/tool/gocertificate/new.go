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

func New(
	c face.Client,
	t *terminal.Terminal,
	input io.Reader,
	output io.WriteCloser,
	open func() (*prompt.Prompt, error),
	clock func() time.Time,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(rootCommand(t, c, output, open, clock))
	result.AddCommand(requestCommand(t, c))
	result.AddCommand(signCommand(t, c, input, open, clock))
	result.AddCommand(discardCommand(t, c))
	result.AddCommand(listCommand(t, c))
	result.AddCommand(checkCommand(t, c))

	return result
}
