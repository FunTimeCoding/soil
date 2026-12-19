package system

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
	"runtime"
)

func OpenBrowser(x context.Context, locator string) {
	switch p := runtime.GOOS; p {
	case constant.Linux:
		run.New().Launch(x, constant.XdgOpenCommand, locator)
	case constant.Darwin:
		run.New().Launch(x, constant.OpenCommand, locator)
	default:
		unexpected.String(p)
	}
}
