package gopackage

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/packager"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/option"
)

func runDebian(
	x context.Context,
	directory string,
	o *option.Debian,
) {
	p := packager.New(
		directory,
		o.Executable,
		o.PackageVersion,
		o.MaintainerName,
		o.MaintainerMail,
	)
	p.SaveConfiguration()

	if o.SystemdUnit {
		p.SaveUnit()
		p.SavePostInstall(o.UpgradeMode)
		p.SavePreRemove()
		p.SavePostRemove()
	}

	p.MoveBinary()
	p.Build(x)
}
