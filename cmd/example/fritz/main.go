package main

import (
	"github.com/funtimecoding/soil/pkg/fritz/example"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.Run(example.Inventory)
}
