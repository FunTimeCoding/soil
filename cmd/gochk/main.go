package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/tool/gochk/check"
	gochkConstant "github.com/funtimecoding/soil/pkg/tool/gochk/constant"
)

func main() {
	s := instrument.NewCommandLine(gochkConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gochkConstant.Identity)
	a.Instrument(s)
	a.String(
		argumentConstant.Port,
		"",
		"Port, multiple values separated by comma",
	)
	a.Parse()
	check.Check(a.GetString(argumentConstant.Port))
}
