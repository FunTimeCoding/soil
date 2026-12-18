package checksum

import (
	"context"
	"fmt"
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/web/file_download"
)

func Download(
	x context.Context,
	v *semver.Version,
	architecture string,
	workDirectory string,
) {
	path := Path(workDirectory)

	if system.FileExists(path) {
		fmt.Printf("Check sum exists: %s\n", path)

		return
	}

	l := Link(v, architecture)
	fmt.Printf("Check sum link: %s\n", l)
	file_download.New(l).MustWrite(x, workDirectory, constant.ChecksumFile)
}
