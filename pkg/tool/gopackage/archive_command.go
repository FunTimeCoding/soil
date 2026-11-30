package gopackage

import (
	"github.com/funtimecoding/soil/pkg/build"
	"github.com/funtimecoding/soil/pkg/console"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/constant"
	"github.com/spf13/cobra"
)

func archiveCommand(
	directory string,
	t *terminal.Terminal,
) *cobra.Command {
	return &cobra.Command{
		Use:   constant.ArchiveUsage,
		Short: "Archive the built binaries for the GitLab package registry",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			var runs int

			for _, name := range build.OutputDirectories(directory) {
				console.Format("Name: %s\n", name)
				console.Format(
					"Output directory: %s\n",
					join.Relative(systemConstant.Temporary, name),
				)

				for _, a := range build.SystemArchitectures() {
					if build.GuessBinaryPath(directory, name, a) != "" {
						build.Archive(directory, name, a)
						runs++
					}
				}
			}

			if runs == 0 {
				t.Exitln("No archive created")
			}
		},
	}
}
