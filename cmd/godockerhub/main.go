package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/docker/hub"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/tool/godockerhub"
	godockerhubConstant "github.com/funtimecoding/soil/pkg/tool/godockerhub/constant"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, godockerhubConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(godockerhubConstant.Identity)
			a.Instrument(s)
			a.String(
				argumentConstant.Image,
				"",
				"Image to list tags for (e.g. library/golang)",
			)
			a.Parse()
			image := a.Required(argumentConstant.Image)
			c := hub.New()
			defer c.Close()
			godockerhub.Run(x, c, image)
		},
	)
}
