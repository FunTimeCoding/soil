package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/docker/hub"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/godockerhub"
	godockerhubConstant "github.com/funtimecoding/soil/pkg/tool/godockerhub/constant"
)

func main() {
	s := instrument.NewCommandLine(godockerhubConstant.Identity)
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
	godockerhub.Run(c, image)
}
