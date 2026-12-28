package interrupt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/windows_service"
)

func RunDaemon(f func(context.Context)) {
	if windows_service.Run(f) {
		return
	}

	x, stop := DaemonContext()
	defer stop()
	f(x)
}
