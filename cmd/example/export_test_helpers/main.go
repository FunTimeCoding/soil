package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/example/export_test_helpers"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			export_test_helpers.ExportTestHelpers(x)
		},
	)
}
