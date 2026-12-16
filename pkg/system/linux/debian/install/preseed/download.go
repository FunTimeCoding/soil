package preseed

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/join"
	"github.com/funtimecoding/soil/pkg/web/file_download"
)

func Download(
	release string,
	workDirectory string,
) {
	name := Name(release)
	path := join.Absolute(workDirectory, name)

	if system.FileExists(path) {
		fmt.Printf("Configuration exists: %s\n", path)

		return
	}

	l := Link(release)
	fmt.Printf("Locator: %s\n", l)
	file_download.New(l).MustWrite(workDirectory, name)
}
