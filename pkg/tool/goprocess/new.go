package goprocess

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/goprocess/constant"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/face"
	"github.com/spf13/cobra"
)

func New(
	work string,
	open func(procfile string) face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:           constant.Identity.Usage(),
		Short:         constant.Identity.Description(),
		SilenceErrors: true,
	}
	result.PersistentFlags().StringP(
		"file",
		"f",
		"Procfile",
		"path to Procfile",
	)
	result.AddCommand(checkCommand(work, t))
	result.AddCommand(runCommand(work, open, t))

	return result
}
