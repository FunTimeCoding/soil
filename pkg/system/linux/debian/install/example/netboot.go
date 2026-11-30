package example

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install"
	"runtime"
)

func Netboot() {
	install.New(system.Home()).DownloadNetboot(
		constant.Bookworm,
		runtime.GOARCH,
	)
}
