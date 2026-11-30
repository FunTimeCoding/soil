package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gocat"
	gocatConstant "github.com/funtimecoding/soil/pkg/tool/gocat/constant"
)

func main() {
	s := instrument.NewCommandLine(gocatConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gocatConstant.Identity)
	a.Instrument(s)
	a.Parse()
	gocat.Run(system.WorkDirectory())
}
