package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/console/prompt"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate"
	gocertificateConstant "github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/client"
	"os"
	"time"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gocertificateConstant.Identity)
			defer func() { s.Flush(recover()) }()
			c := client.NewEnvironment()
			defer c.Close()
			o := gocertificate.New(
				c,
				terminal.New(s),
				os.Stdin,
				os.Stdout,
				prompt.Open,
				time.Now,
			)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gocertificateConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
