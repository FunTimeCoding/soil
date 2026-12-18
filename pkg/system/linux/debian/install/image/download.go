package image

import (
	"context"
	"fmt"
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/join"
	"github.com/funtimecoding/soil/pkg/web/file_download"
)

func Download(
	x context.Context,
	v *semver.Version,
	architecture string,
	workDirectory string,
) {
	i := Name(v, architecture)
	path := join.Absolute(workDirectory, i)

	if system.FileExists(path) {
		fmt.Printf("Image exists: %s\n", path)

		return
	}

	l := Link(v, architecture, i)
	fmt.Printf("Image link: %s\n", l)
	file_download.New(l).MustWrite(x, workDirectory, i)
}
