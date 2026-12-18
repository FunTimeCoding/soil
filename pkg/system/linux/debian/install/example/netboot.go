package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install"
	"runtime"
)

func Netboot(x context.Context) {
	install.New(system.Home()).DownloadNetboot(
		x,
		constant.Bookworm,
		runtime.GOARCH,
	)
}
