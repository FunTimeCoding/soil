package interrupt

import (
	"context"
	"os"
	"syscall"
)

func DaemonContext() (context.Context, func()) {
	return root(0, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
}
