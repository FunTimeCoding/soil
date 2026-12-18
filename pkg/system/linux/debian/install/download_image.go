package install

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install/image"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install/image/checksum"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install/release"
)

func (c *Client) DownloadImage(
	x context.Context,
	r *release.Release,
	architecture string,
) {
	image.Download(x, r.Version(), architecture, c.workDirectory)
	checksum.Download(x, r.Version(), architecture, c.workDirectory)
}
