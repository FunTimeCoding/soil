package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install"
	"runtime"
)

func Packer(x context.Context) {
	install.New(system.Home()).Packer(x, constant.Bookworm, runtime.GOARCH)
}
