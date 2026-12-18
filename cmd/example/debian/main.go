package main

import (
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/system/linux/debian/install/example"
)

func main() {
	interrupt.Run(example.Download)
}
