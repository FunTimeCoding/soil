package main

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/pushover"
)

func main() {
	p := pushover.NewEnvironment()
	defer p.Close()
	errors.PanicOnError(p.Send("test"))
}
