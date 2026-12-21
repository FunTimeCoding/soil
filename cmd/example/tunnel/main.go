package main

import (
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/ssh/tunnel/example"
)

func main() {
	interrupt.Run(example.Forward)
}
