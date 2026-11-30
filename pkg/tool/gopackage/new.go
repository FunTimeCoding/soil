package gopackage

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/option"
	"github.com/spf13/cobra"
)

func New(
	directory string,
	d *option.Debian,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.Identity.Usage(),
		Short: constant.Identity.Description(),
	}
	result.AddCommand(archiveCommand(directory, t))
	result.AddCommand(alpineCommand(directory))
	result.AddCommand(debianCommand(directory, d, t))

	return result
}
