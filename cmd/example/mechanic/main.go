package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/web/example/mechanic"
	"github.com/spf13/pflag"
)

func main() {
	address := pflag.String("address", ":8099", "listen address")
	extended := pflag.String("extended", "", "htmx source, empty for default")
	serverSide := pflag.String(
		"server-side",
		"",
		"server-sent event extension source, empty for default",
	)
	pflag.Parse()
	interrupt.RunDaemon(
		func(x context.Context) {
			mechanic.Mechanic(x, *address, *extended, *serverSide)
		},
	)
}
