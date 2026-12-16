package packager_tester

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/linux/alpine/packager"
)

func StripTemporaryPrefix(p *packager.Packager) {
	d := "gopackageapk-goexample"
	p.WorkDirectory = system.DirectoryTail(p.WorkDirectory, d)
	p.ControlDirectory = system.DirectoryTail(p.ControlDirectory, d)
	p.ArchiveDirectory = system.DirectoryTail(p.ArchiveDirectory, d)
}
