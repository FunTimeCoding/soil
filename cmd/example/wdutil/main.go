package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/macos/check/wdutil"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			wdutil.Check(x)
		},
	)
}
