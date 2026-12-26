package interrupt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt/constant"
	"os"
	"syscall"
)

func Context() (context.Context, func()) {
	return root(constant.Grace, os.Interrupt, syscall.SIGTERM)
}
