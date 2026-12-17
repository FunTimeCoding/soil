package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/example/rename_test_homes"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			rename_test_homes.RenameTestHomes(x)
		},
	)
}
