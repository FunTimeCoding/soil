package gopackage

import (
	"github.com/funtimecoding/soil/pkg/system/linux/alpine/packager"
	"github.com/funtimecoding/soil/pkg/tool/gopackage/option"
)

func runAlpine(
	directory string,
	o *option.Alpine,
) {
	p := packager.New(directory, o.Executable, o.PackageVersion)
	p.CreateWorkspace()
	p.CopyBinary()
	p.WritePKGINFO(p.CreateArchive())
	p.CreateControlTar()
	p.ConcatenateTars()
	p.Cleanup()
}
