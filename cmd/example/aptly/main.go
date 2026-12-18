package main

import (
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/aptly/example"
)

func main() {
	interrupt.Run(example.Upload)
}
