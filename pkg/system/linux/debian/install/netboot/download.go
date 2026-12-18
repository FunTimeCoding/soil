package netboot

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/join"
	"github.com/funtimecoding/soil/pkg/web/file_download"
)

func Download(
	x context.Context,
	release string,
	architecture string,
	workDirectory string,
) {
	name := Name(release)
	path := join.Absolute(workDirectory, name)

	if system.FileExists(path) {
		fmt.Printf("Archive exists: %s\n", path)

		return
	}

	l := Link(release, architecture)
	fmt.Printf("Locator: %s\n", l)
	file_download.New(l).MustWrite(x, workDirectory, name)
}
