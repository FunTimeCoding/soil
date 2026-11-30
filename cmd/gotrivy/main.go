package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/tool/gotrivy"
	gotrivyConstant "github.com/funtimecoding/soil/pkg/tool/gotrivy/constant"
)

func main() {
	s := instrument.NewCommandLine(gotrivyConstant.Identity)
	defer func() { s.Flush(recover()) }()
	a := argument.NewInstance(gotrivyConstant.Identity)
	a.Instrument(s)
	a.Parse()
	gotrivy.Run(client.NewEnvironment())
}
