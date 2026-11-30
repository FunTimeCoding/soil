package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/microsoft/graph"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gograph"
	gographConstant "github.com/funtimecoding/soil/pkg/tool/gograph/constant"
)

func main() {
	s := instrument.NewCommandLine(gographConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gographConstant.Identity)
	a.Instrument(s)
	a.Parse()
	t := terminal.New(s)

	if c := a.RequiredPositional(0, "COMMAND"); c != gographConstant.Login {
		t.Exitf("unknown command: %s\n", c)
	}

	c := graph.NewEnvironment()
	defer c.Close()
	e := gograph.Run(c)

	if validation.Is(e) {
		c.Close()
		t.Exitf("%s\n", e)
	}

	errors.PanicOnError(e)
}
