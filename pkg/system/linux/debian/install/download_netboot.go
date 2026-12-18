package install

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/join"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install/netboot"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install/preseed"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install/release"
)

func (c *Client) DownloadNetboot(
	x context.Context,
	r *release.Release,
	architecture string,
) {
	inputArchive := join.Absolute(c.workDirectory, netboot.Name(r.Codename))
	netboot.Download(x, r.Codename, architecture, c.workDirectory)
	inputConfiguration := join.Absolute(
		c.workDirectory,
		preseed.Name(r.Codename),
	)
	preseed.Download(x, r.Codename, c.workDirectory)
	temporary := join.Absolute(c.workDirectory, "patched_netboot")

	if system.FileExists(temporary) {
		system.Remove(temporary)
	}

	PrepareNetBoot(
		inputArchive,
		join.Absolute(c.workDirectory, "patched_netboot.tar.gz"),
		inputConfiguration,
		temporary,
	)
	system.Remove(temporary)
}
