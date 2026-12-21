package gopackage

import (
	"github.com/funtimecoding/soil/pkg/semantic_version"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/option"
	"github.com/spf13/cobra"
)

func alpineCommand(directory string) *cobra.Command {
	return &cobra.Command{
		Use:   constant.AlpineUsage,
		Short: "Build an Alpine APK package from an executable",
		Args:  cobra.ExactArgs(2),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			o := option.NewAlpine()
			o.Executable = arguments[0]
			o.PackageVersion = semantic_version.Trim(arguments[1])
			runAlpine(directory, o)
		},
	}
}
