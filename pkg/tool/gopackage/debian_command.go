package gopackage

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/semantic_version"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/option"
	"github.com/spf13/cobra"
)

func debianCommand(
	directory string,
	o *option.Debian,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.DebianUsage,
		Short: "Build a Debian package from an executable, through dpkg-deb",
		Args:  cobra.ExactArgs(2),
		Run: func(
			c *cobra.Command,
			arguments []string,
		) {
			o.Executable = arguments[0]
			o.PackageVersion = semantic_version.Trim(arguments[1])

			if o.MaintainerName == "" || o.MaintainerMail == "" {
				t.Exitf(
					"--%s and --%s are required, or %s and %s\n",
					argumentConstant.MaintainerName,
					argumentConstant.MaintainerMail,
					constant.MaintainerNameEnvironment,
					constant.MaintainerMailEnvironment,
				)
			}

			if o.UpgradeMode != systemConstant.DebianUpgradeRestart &&
				o.UpgradeMode != systemConstant.DebianUpgradeKeep {
				t.Exitf(
					"unknown upgrade mode: %s\nexpected %s or %s\n",
					o.UpgradeMode,
					systemConstant.DebianUpgradeRestart,
					systemConstant.DebianUpgradeKeep,
				)
			}

			if !o.SystemdUnit && c.Flags().Changed(argumentConstant.UpgradeMode) {
				t.Exitf(
					"--%s requires --%s\n",
					argumentConstant.UpgradeMode,
					argumentConstant.Unit,
				)
			}

			runDebian(c.Context(), directory, o)
		},
	}
	f := result.Flags()
	f.StringVar(
		&o.MaintainerName,
		argumentConstant.MaintainerName,
		o.MaintainerName,
		"AN Other",
	)
	f.StringVar(
		&o.MaintainerMail,
		argumentConstant.MaintainerMail,
		o.MaintainerMail,
		"another@example.org",
	)
	f.BoolVar(
		&o.SystemdUnit,
		argumentConstant.Unit,
		false,
		"Create systemd unit",
	)
	f.StringVar(
		&o.UpgradeMode,
		argumentConstant.UpgradeMode,
		systemConstant.DebianUpgradeRestart,
		"Systemd service handling on package upgrade: restart or keep",
	)

	return result
}
