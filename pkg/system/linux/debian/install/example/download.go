package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install"
	"runtime"
)

func Download(x context.Context) {
	install.CheckLatestImage(x)
	install.New(system.Home()).DownloadImage(
		x,
		constant.Bookworm,
		runtime.GOARCH,
	)
}
